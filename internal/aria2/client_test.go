package aria2

import (
	"testing"
)

func TestNewClient(t *testing.T) {
	client := NewClient("http://localhost:6800/jsonrpc")

	if client == nil {
		t.Fatal("NewClient returned nil")
	}

	if client.endpoint != "http://localhost:6800/jsonrpc" {
		t.Errorf("Expected endpoint http://localhost:6800/jsonrpc, got %s", client.endpoint)
	}
}

func TestClientAddUri(t *testing.T) {
	// This test requires aria2 to be running
	// Skip if not available
	client := NewClient("http://localhost:6800/jsonrpc")

	gid, err := client.AddUri("http://example.com/test.zip", nil)
	if err != nil {
		t.Skip("aria2 not running, skipping test")
	}

	if gid == "" {
		t.Error("AddUri returned empty GID")
	}

	// Clean up
	client.Remove(gid)
}
