package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateAria2Config(t *testing.T) {
	// Create temp directory
	tmpDir, err := os.MkdirTemp("", "aria2-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	configPath := filepath.Join(tmpDir, "aria2.conf")

	// Test default config generation
	err = GenerateDefaultConfig(configPath)
	if err != nil {
		t.Fatalf("GenerateDefaultConfig failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Fatal("Config file was not created")
	}

	// Read and verify content
	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config: %v", err)
	}

	configStr := string(content)

	// Check for required settings
	requiredSettings := []string{
		"enable-rpc=true",
		"rpc-listen-port=6800",
		"dir=~/Downloads",
	}

	for _, setting := range requiredSettings {
		if !contains(configStr, setting) {
			t.Errorf("Config missing required setting: %s", setting)
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || contains(s[1:], substr)))
}
