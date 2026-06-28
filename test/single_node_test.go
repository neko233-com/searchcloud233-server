package test

import (
	"net/http"
	"os/exec"
	"testing"
	"time"
)

func TestSingleNodeStartup(t *testing.T) {
	// Start server in standalone mode
	cmd := exec.Command("../searchcloud233-server.exe", "-config", "../config.yaml")
	cmd.Dir = ".."

	if err := cmd.Start(); err != nil {
		t.Fatalf("failed to start server: %v", err)
	}

	// Wait for server to be ready
	time.Sleep(2 * time.Second)

	// Test REST endpoint
	resp, err := http.Get("http://localhost:8080/v1/cluster/status")
	if err != nil {
		t.Fatalf("failed to connect to REST API: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	// Stop server
	cmd.Process.Kill()
	cmd.Wait()
}

func TestSingleNodeIndexOperations(t *testing.T) {
	cmd := exec.Command("../searchcloud233-server.exe", "-config", "../config.yaml")
	cmd.Dir = ".."

	if err := cmd.Start(); err != nil {
		t.Fatalf("failed to start server: %v", err)
	}
	defer func() {
		cmd.Process.Kill()
		cmd.Wait()
	}()

	time.Sleep(2 * time.Second)

	// Test ES compatibility endpoint
	resp, err := http.Get("http://localhost:8080/es/testindex/_search")
	if err != nil {
		t.Fatalf("failed to connect to ES endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}
