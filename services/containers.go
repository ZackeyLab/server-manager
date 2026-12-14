package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/ZackeyLab/server-manager/models"
)

var dockerClient = &http.Client{
	Transport: &http.Transport{
		DialContext: func(
			ctx context.Context,
			network string,
			addr string,
		) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(
				ctx,
				"unix",
				"/var/run/docker.sock",
			)
		},
	},
	Timeout: 3 * time.Second,
}

// コンテナ一覧の取得
func GetContainers() ([]models.Container, error) {
	response, err := dockerClient.Get(
		"http://docker/containers/json?all=true",
	)

	if err != nil {
		return nil, fmt.Errorf("failed to connect to Docker")
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Docker API request failed")
	}

	containers := []models.Container{}

	if err := json.NewDecoder(response.Body).Decode(&containers); err != nil {
		return nil, fmt.Errorf("failed to decode containers")
	}

	return containers, nil
}