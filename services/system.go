package services

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/ZackeyLab/server-manager/models"
)

// システム構成情報の取得
func GetSystem() (models.System, error) {
	system, err := getSystemInfo()
	if err != nil {
		return models.System{}, err
	}

	cpu, err := getCPUInfo()
	if err != nil {
		return models.System{}, err
	}

	memory, swap, err := getMemory()
	if err != nil {
		return models.System{}, err
	}

	storage, err := getStorage()
	if err != nil {
		return models.System{}, err
	}

	network, err := getNetworkInfo()
	if err != nil {
		return models.System{}, err
	}

	return models.System{
		System:  system,
		CPU:     cpu,
		Memory:  memory.Capacity,
		Swap:    swap.Capacity,
		Storage: storage.Capacity,
		Network: network,
	}, nil
}

// OS・ホスト情報の取得
func getSystemInfo() (models.SystemInfo, error) {
	hostname, err := readText(hostRoot + "/etc/hostname")
	if err != nil {
		return models.SystemInfo{}, err
	}

	kernel, err := readText(hostProc + "/sys/kernel/osrelease")
	if err != nil {
		return models.SystemInfo{}, err
	}

	data, err := readText(hostRoot + "/etc/os-release")
	if err != nil {
		return models.SystemInfo{}, err
	}

	osName := "Unknown"

	for _, line := range strings.Split(data, "\n") {
		key, value, ok := strings.Cut(line, "=")

		if ok && key == "PRETTY_NAME" {
			osName = strings.Trim(value, "\"")
			break
		}
	}

	return models.SystemInfo{
		Hostname:     hostname,
		OS:           osName,
		Kernel:       kernel,
		Architecture: runtime.GOARCH,
	}, nil
}

// CPU構成情報の取得
func getCPUInfo() (models.CPUInfo, error) {
	data, err := readText(hostProc + "/cpuinfo")
	if err != nil {
		return models.CPUInfo{}, err
	}

	name := ""
	implementer := ""
	part := ""

	processors := make([]int, 0)

	for _, line := range strings.Split(data, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		switch key {
		case "model name":
			if name == "" {
				name = value
			}

		case "processor":
			id, err := strconv.Atoi(value)
			if err == nil {
				processors = append(processors, id)
			}

		case "CPU implementer":
			implementer = value

		case "CPU part":
			part = value
		}
	}

	if len(processors) == 0 {
		return models.CPUInfo{},
			fmt.Errorf("invalid CPU information")
	}

	// ARMなどでモデル名が存在しない場合
	if name == "" {
		switch {
		case implementer == "0x41" && part == "0xd0b":
			name = "ARM Cortex-A76"

		case part != "":
			name = "ARM CPU (" + implementer + "/" + part + ")"

		default:
			name = "Unknown"
		}
	}

	cores := make(map[string]bool)
	topologyAvailable := true

	for _, id := range processors {
		path := fmt.Sprintf(
			"%s/devices/system/cpu/cpu%d/topology/thread_siblings_list",
			hostSys,
			id,
		)

		siblings, err := readText(path)

		if err != nil || siblings == "" {
			topologyAvailable = false
			break
		}

		cores[siblings] = true
	}

	coreCount := 0

	if topologyAvailable {
		coreCount = len(cores)
	}

	return models.CPUInfo{
		Name:         name,
		Cores:        coreCount,
		Threads:      len(processors),
		MaxFrequency: getCPUMaxFrequency(),
	}, nil
}

// CPU最大周波数の取得
func getCPUMaxFrequency() *uint64 {
	paths, _ := filepath.Glob(
		hostSys + "/devices/system/cpu/cpu*/cpufreq/cpuinfo_max_freq",
	)

	var maxFrequency uint64

	for _, path := range paths {
		data, err := readText(path)
		if err != nil {
			continue
		}

		value, err := strconv.ParseUint(data, 10, 64)
		if err != nil {
			continue
		}

		// kHzからHzに変換
		frequency := value * 1000

		if frequency > maxFrequency {
			maxFrequency = frequency
		}
	}

	if maxFrequency == 0 {
		return nil
	}

	return &maxFrequency
}