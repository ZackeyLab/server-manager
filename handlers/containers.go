package handlers

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Container struct {
	ID     string            `json:"id"`
	Names  []string          `json:"names"`
	Image  string            `json:"image"`
	State  string            `json:"state"`
	Status string            `json:"status"`
	Labels map[string]string `json:"labels"`
	Ports  []Port            `json:"ports"`
}

type Port struct {
	IP          string `json:"ip"`
	PrivatePort int    `json:"privatePort"`
	PublicPort  int    `json:"publicPort"`
	Type        string `json:"type"`
}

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

func Containers(c *gin.Context) {
	response, err := dockerClient.Get(
		"http://docker/containers/json?all=true",
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to connect to Docker",
		})
		return
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Docker API request failed",
		})
		return
	}

	containers := []Container{}

	if err := json.NewDecoder(response.Body).Decode(&containers); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to decode containers",
		})
		return
	}

	c.JSON(http.StatusOK, containers)
}