package services

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ZackeyLab/server-manager/models"
)

// ステータス情報の取得
func GetStatus() (models.Status, error) {
	uptime, err := getUptime()
	if err != nil {
		return models.Status{}, err
	}

	memory, swap, err := getMemory()
	if err != nil {
		return models.Status{}, err
	}

	storage, err := getStorage()
	if err != nil {
		return models.Status{}, err
	}

	cpu, network, err := getActivity()
	if err != nil {
		return models.Status{}, err
	}

	return models.Status{
		System: models.SystemStatus{
			Uptime: uptime,
		},
		CPU:     cpu,
		Memory:  memory,
		Swap:    swap,
		Storage: storage,
		Network: network,
	}, nil
}

// ホストOSの稼働時間
func getUptime() (uint64, error) {
	data, err := readText(hostProc + "/uptime")
	if err != nil {
		return 0, err
	}

	fields := strings.Fields(data)

	if len(fields) == 0 {
		return 0, fmt.Errorf("invalid uptime information")
	}

	value, err := strconv.ParseFloat(fields[0], 64)

	if err != nil || value < 0 {
		return 0, fmt.Errorf("invalid uptime value")
	}

	return uint64(value), nil
}

// CPU・ネットワークの稼働状況を測定
func getActivity() (
	models.CPUStatus,
	models.NetworkStatus,
	error,
) {
	total1, idle1, err := readCPUStat()
	if err != nil {
		return models.CPUStatus{}, models.NetworkStatus{}, err
	}

	network1, err := readNetworkStat()
	if err != nil {
		return models.CPUStatus{}, models.NetworkStatus{}, err
	}

	start := time.Now()

	time.Sleep(500 * time.Millisecond)

	network2, err := readNetworkStat()
	elapsed := time.Since(start).Seconds()

	if err != nil {
		return models.CPUStatus{}, models.NetworkStatus{}, err
	}

	total2, idle2, err := readCPUStat()
	if err != nil {
		return models.CPUStatus{}, models.NetworkStatus{}, err
	}

	if total2 <= total1 || idle2 < idle1 {
		return models.CPUStatus{}, models.NetworkStatus{},
			fmt.Errorf("invalid CPU statistics")
	}

	total := total2 - total1
	idle := idle2 - idle1

	if idle > total {
		return models.CPUStatus{}, models.NetworkStatus{},
			fmt.Errorf("invalid CPU idle time")
	}

	cpu := models.CPUStatus{
		Usage:       float64(total-idle) / float64(total) * 100,
		Temperature: getCPUTemperature(),
	}

	network := calculateNetworkRate(
		network1,
		network2,
		elapsed,
	)

	return cpu, network, nil
}

// CPU累計処理時間の取得
func readCPUStat() (uint64, uint64, error) {
	data, err := readText(hostProc + "/stat")
	if err != nil {
		return 0, 0, err
	}

	line := strings.SplitN(data, "\n", 2)[0]
	fields := strings.Fields(line)

	if len(fields) < 9 || fields[0] != "cpu" {
		return 0, 0, fmt.Errorf("invalid CPU statistics")
	}

	var values [8]uint64
	var total uint64

	for i := range values {
		value, err := strconv.ParseUint(fields[i+1], 10, 64)
		if err != nil {
			return 0, 0, err
		}

		values[i] = value
		total += value
	}

	idle := values[3] + values[4]

	return total, idle, nil
}

// CPU温度の取得
func getCPUTemperature() *float64 {
	paths, _ := filepath.Glob(
		hostSys + "/class/thermal/thermal_zone*",
	)

	for _, path := range paths {
		zoneType, err := readText(filepath.Join(path, "type"))
		if err != nil {
			continue
		}

		switch zoneType {
		case "cpu-thermal", "cpu_thermal", "x86_pkg_temp":
		default:
			continue
		}

		data, err := os.ReadFile(filepath.Join(path, "temp"))
		if err != nil {
			continue
		}

		value, err := strconv.ParseFloat(
			strings.TrimSpace(string(data)), 64,
		)

		if err != nil {
			continue
		}

		temperature := value / 1000

		return &temperature
	}

	return nil
}