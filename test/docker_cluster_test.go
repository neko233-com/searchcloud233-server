package test

import (
	"net/http"
	"os/exec"
	"testing"
	"time"
)

func TestDockerClusterUp(t *testing.T) {
	// Build docker image
	build := exec.Command("docker", "compose", "build")
	build.Dir = ".."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("docker build failed: %v\n%s", err, output)
	}

	// Start cluster
	up := exec.Command("docker", "compose", "up", "-d")
	up.Dir = ".."
	if output, err := up.CombinedOutput(); err != nil {
		t.Fatalf("docker compose up failed: %v\n%s", err, output)
	}

	// Wait for cluster to be ready
	time.Sleep(10 * time.Second)

	// Verify all 3 nodes are accessible
	for port := 8081; port <= 8083; port++ {
		resp, err := http.Get("http://localhost:" + itoa(port) + "/v1/cluster/status")
		if err != nil {
			t.Errorf("node on port %d not responding: %v", port, err)
			continue
		}
		resp.Body.Close()
		t.Logf("Node on port %d: OK", port)
	}
}

func TestDockerClusterScaleDown(t *testing.T) {
	// Stop node3
	stop := exec.Command("docker", "compose", "stop", "node3")
	stop.Dir = ".."
	if output, err := stop.CombinedOutput(); err != nil {
		t.Fatalf("docker stop node3 failed: %v\n%s", err, output)
	}

	time.Sleep(3 * time.Second)

	// Verify remaining nodes still respond
	for port := 8081; port <= 8082; port++ {
		resp, err := http.Get("http://localhost:" + itoa(port) + "/v1/cluster/status")
		if err != nil {
			t.Errorf("node on port %d not responding after scale down: %v", port, err)
			continue
		}
		resp.Body.Close()
		t.Logf("Node on port %d: OK after scale down", port)
	}
}

func TestDockerClusterScaleUp(t *testing.T) {
	// Start node3 again
	start := exec.Command("docker", "compose", "start", "node3")
	start.Dir = ".."
	if output, err := start.CombinedOutput(); err != nil {
		t.Fatalf("docker start node3 failed: %v\n%s", err, output)
	}

	time.Sleep(5 * time.Second)

	// Verify all 3 nodes are accessible
	for port := 8081; port <= 8083; port++ {
		resp, err := http.Get("http://localhost:" + itoa(port) + "/v1/cluster/status")
		if err != nil {
			t.Errorf("node on port %d not responding after scale up: %v", port, err)
			continue
		}
		resp.Body.Close()
		t.Logf("Node on port %d: OK after scale up", port)
	}
}

func TestDockerClusterDown(t *testing.T) {
	down := exec.Command("docker", "compose", "down")
	down.Dir = ".."
	if output, err := down.CombinedOutput(); err != nil {
		t.Fatalf("docker compose down failed: %v\n%s", err, output)
	}
	t.Log("Docker cluster stopped successfully")
}

func itoa(i int) string {
	return string(rune('0'+i/10)) + string(rune('0'+i%10))
}
