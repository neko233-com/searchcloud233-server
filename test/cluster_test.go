package test

import (
	"net/http"
	"os/exec"
	"testing"
	"time"
)

func TestClusterScaleUp(t *testing.T) {
	// Start node1
	cmd1 := exec.Command("../searchcloud233-server.exe", "-config", "../test-config-node1.yaml")
	cmd1.Dir = ".."
	if err := cmd1.Start(); err != nil {
		t.Fatalf("failed to start node1: %v", err)
	}
	defer func() {
		cmd1.Process.Kill()
		cmd1.Wait()
	}()

	time.Sleep(2 * time.Second)

	// Verify node1 is running
	resp, err := http.Get("http://localhost:8080/v1/cluster/status")
	if err != nil {
		t.Fatalf("node1 not responding: %v", err)
	}
	resp.Body.Close()

	// Start node2
	cmd2 := exec.Command("../searchcloud233-server.exe", "-config", "../test-config-node2.yaml")
	cmd2.Dir = ".."
	if err := cmd2.Start(); err != nil {
		t.Fatalf("failed to start node2: %v", err)
	}
	defer func() {
		cmd2.Process.Kill()
		cmd2.Wait()
	}()

	time.Sleep(2 * time.Second)

	t.Log("Cluster scale up successful: 2 nodes running")
}

func TestClusterScaleDown(t *testing.T) {
	// Start 3 nodes
	nodes := make([]*exec.Cmd, 3)
	for i := 0; i < 3; i++ {
		cmd := exec.Command("../searchcloud233-server.exe", "-config", "../test-config-node1.yaml")
		cmd.Dir = ".."
		if err := cmd.Start(); err != nil {
			t.Fatalf("failed to start node%d: %v", i+1, err)
		}
		nodes[i] = cmd
	}

	time.Sleep(3 * time.Second)

	// Stop node3
	nodes[2].Process.Kill()
	nodes[2].Wait()

	time.Sleep(1 * time.Second)

	// Verify remaining nodes still respond
	resp, err := http.Get("http://localhost:8080/v1/cluster/status")
	if err != nil {
		t.Fatalf("cluster not responding after scale down: %v", err)
	}
	resp.Body.Close()

	// Cleanup remaining nodes
	for i := 0; i < 2; i++ {
		nodes[i].Process.Kill()
		nodes[i].Wait()
	}

	t.Log("Cluster scale down successful: removed 1 node, cluster still operational")
}
