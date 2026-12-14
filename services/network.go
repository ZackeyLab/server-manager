package services

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/ZackeyLab/server-manager/models"
)

// 内部測定用の累計通信量
type networkStat struct {
	Rx uint64
	Tx uint64
}

// ネットワーク累計通信量の取得
func readNetworkStat() (map[string]networkStat, error) {
	data, err := readText(hostProc + "/1/net/dev")
	if err != nil {
		return nil, err
	}

	stats := make(map[string]networkStat)

	for _, line := range strings.Split(data, "\n") {
		name, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}

		name = strings.TrimSpace(name)

		// 物理ネットワークインターフェースのみ集計
		if _, err := os.Stat(
			hostSys + "/class/net/" + name + "/device",
		); err != nil {
			continue
		}

		fields := strings.Fields(value)

		if len(fields) < 16 {
			continue
		}

		rx, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			return nil, err
		}

		tx, err := strconv.ParseUint(fields[8], 10, 64)
		if err != nil {
			return nil, err
		}

		stats[name] = networkStat{
			Rx: rx,
			Tx: tx,
		}
	}

	if len(stats) == 0 {
		return nil, fmt.Errorf("no physical network interfaces found")
	}

	return stats, nil
}

// ネットワーク通信速度の算出
func calculateNetworkRate(
	before map[string]networkStat,
	after map[string]networkStat,
	elapsed float64,
) models.NetworkStatus {
	var rx uint64
	var tx uint64

	if elapsed <= 0 {
		return models.NetworkStatus{}
	}

	for name, current := range after {
		previous, ok := before[name]

		if !ok {
			continue
		}

		if current.Rx >= previous.Rx {
			rx += current.Rx - previous.Rx
		}

		if current.Tx >= previous.Tx {
			tx += current.Tx - previous.Tx
		}
	}

	return models.NetworkStatus{
		RxRate: uint64(float64(rx) / elapsed),
		TxRate: uint64(float64(tx) / elapsed),
	}
}

// ホスト側のネットワーク構成情報
func getNetworkInfo() ([]models.NetworkInfo, error) {
	data, err := os.ReadFile(
		hostRoot + "/var/lib/server-manager/network.json",
	)

	if err != nil {
		return nil, err
	}

	var interfaces []struct {
		Name     string `json:"ifname"`
		Address  string `json:"address"`
		AddrInfo []struct {
			Family    string `json:"family"`
			Local     string `json:"local"`
			PrefixLen int    `json:"prefixlen"`
		} `json:"addr_info"`
	}

	if err := json.Unmarshal(data, &interfaces); err != nil {
		return nil, err
	}

	networks := make([]models.NetworkInfo, 0)

	for _, iface := range interfaces {
		info := models.NetworkInfo{
			Interface:  iface.Name,
			MACAddress: iface.Address,
			IPv4:       []string{},
			IPv6:       []string{},
		}

		for _, addr := range iface.AddrInfo {
			cidr := fmt.Sprintf(
				"%s/%d",
				addr.Local,
				addr.PrefixLen,
			)

			switch addr.Family {
			case "inet":
				info.IPv4 = append(info.IPv4, cidr)

			case "inet6":
				info.IPv6 = append(info.IPv6, cidr)
			}
		}

		networks = append(networks, info)
	}

	return networks, nil
}