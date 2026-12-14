package services

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/ZackeyLab/server-manager/models"
	"github.com/shirou/gopsutil/v4/disk"
)

const (
	hostProc    = "/host/proc"
	hostSys     = "/host/sys"
	hostRoot    = "/host/root"
	hostStorage = "/host/storage"
)

// メモリ・スワップ情報の取得
func getMemory() (models.CapacityStatus, models.CapacityStatus, error) {
	file, err := os.Open(hostProc + "/meminfo")
	if err != nil {
		return models.CapacityStatus{}, models.CapacityStatus{}, err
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

		if err == nil {
			values[key] = value * 1024
		}
	}

	if err := scanner.Err(); err != nil {
		return models.CapacityStatus{}, models.CapacityStatus{}, err
	}

	total, totalOK := values["MemTotal"]
	available, availableOK := values["MemAvailable"]
	swapTotal, swapTotalOK := values["SwapTotal"]
	swapFree, swapFreeOK := values["SwapFree"]

	if !totalOK || !availableOK || total == 0 || available > total ||
		!swapTotalOK || !swapFreeOK || swapFree > swapTotal {
		return models.CapacityStatus{}, models.CapacityStatus{},
			fmt.Errorf("invalid memory information")
	}

	memory := models.CapacityStatus{
		Capacity: models.Capacity{Total: total},
		Used:     total - available,
	}

	swap := models.CapacityStatus{
		Capacity: models.Capacity{Total: swapTotal},
		Used:     swapTotal - swapFree,
	}

	return memory, swap, nil
}

// ストレージ情報の取得
func getStorage() (models.CapacityStatus, error) {
	storage, err := disk.Usage(hostStorage)

	if err != nil {
		return models.CapacityStatus{}, err
	}

	return models.CapacityStatus{
		Capacity: models.Capacity{Total: storage.Total},
		Used:     storage.Used,
	}, nil
}

// テキストファイルの読み込み
func readText(path string) (string, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(data)), nil
}