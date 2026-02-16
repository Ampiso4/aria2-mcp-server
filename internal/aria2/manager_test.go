package aria2

import (
	"testing"
)

func TestNewManager(t *testing.T) {
	manager := NewManager("http://localhost:6800/jsonrpc")

	if manager == nil {
		t.Fatal("NewManager returned nil")
	}

	if manager.endpoint != "http://localhost:6800/jsonrpc" {
		t.Errorf("Expected endpoint http://localhost:6800/jsonrpc, got %s", manager.endpoint)
	}
}

func TestManagerIsRunning(t *testing.T) {
	manager := NewManager("http://localhost:6800/jsonrpc")

	running, err := manager.IsRunning()
	if err != nil {
		t.Skip("aria2 not available, skipping test")
	}

	if !running {
		t.Error("Expected aria2 to be running")
	}
}
