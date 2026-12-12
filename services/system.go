package services

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"path/filepath"
	"time"

	"github.com/ZackeyLab/server-manager/models"
)

func GetMemory() (models.Memory, error) {
	file, err := os.Open("/host/proc/meminfo")
	if err != nil {
		return models.Memory{}, err
	}
	defer file.Close()

	values := make(map[string]uint64)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())

		if len(fields) < 2 {
			continue
		}

		key := strings.TrimSuffix(fields[0], ":")

		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}

		values[key] = value
	}

	if err := scanner.Err(); err != nil {
		return models.Memory{}, err
	}

	total := values["MemTotal"] * 1024
	available, ok := values["MemAvailable"]
	available *= 1024

	if total == 0 || !ok || available > total {
		return models.Memory{}, fmt.Errorf("invalid memory information")
	}

	used := total - available
	usage := float64(used) / float64(total) * 100

	return models.Memory{
		Total: total,
		Used:  used,
		Usage: usage,
	}, nil
}

func GetCPU() (models.CPU, error) {
	data, err := os.ReadFile("/host/proc/cpuinfo")
	if err != nil {
		return models.CPU{}, err
	}

	name := ""
	cores := 0

	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		switch key {
		case "model name":
			name = value
		case "processor":
			cores++
		}
	}

	if name == "" {
		name = "Unknown"
	}

	usage, err := getCPUUsage()
	if err != nil {
		return models.CPU{}, err
	}

	return models.CPU{
		Name:        name,
		Cores:       cores,
		Usage:       usage,
		Temperature: getCPUTemperature(),
	}, nil
}

func getCPUUsage() (float64, error) {
	total1, idle1, err := readCPUStat()
	if err != nil {
		return 0, err
	}

	time.Sleep(500 * time.Millisecond)

	total2, idle2, err := readCPUStat()
	if err != nil {
		return 0, err
	}

	if total2 <= total1 || idle2 < idle1 {
		return 0, fmt.Errorf("invalid CPU statistics")
	}

	total := total2 - total1
	idle := idle2 - idle1

	if idle > total {
		return 0, fmt.Errorf("invalid CPU idle time")
	}

	return float64(total-idle) / float64(total) * 100, nil
}

func readCPUStat() (uint64, uint64, error) {
	data, err := os.ReadFile("/host/proc/stat")
	if err != nil {
		return 0, 0, err
	}

	line := strings.SplitN(string(data), "\n", 2)[0]
	fields := strings.Fields(line)

	if len(fields) < 9 || fields[0] != "cpu" {
		return 0, 0, fmt.Errorf("invalid CPU statistics")
	}

	values := make([]uint64, 8)

	for i := range values {
		value, err := strconv.ParseUint(fields[i+1], 10, 64)
		if err != nil {
			return 0, 0, err
		}

		values[i] = value
	}

	var total uint64

	for _, value := range values {
		total += value
	}

	idle := values[3] + values[4]

	return total, idle, nil
}

func getCPUTemperature() *float64 {
	paths, _ := filepath.Glob(
		"/host/sys/class/thermal/thermal_zone*",
	)

	for _, path := range paths {
		data, err := os.ReadFile(filepath.Join(path, "type"))
		if err != nil {
			continue
		}

		zoneType := strings.TrimSpace(string(data))

		switch zoneType {
		case "cpu-thermal", "cpu_thermal", "x86_pkg_temp":
		default:
			continue
		}

		data, err = os.ReadFile(filepath.Join(path, "temp"))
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