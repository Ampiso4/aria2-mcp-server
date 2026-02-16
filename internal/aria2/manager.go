package aria2

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/ampisoa/alaivo-mcp-server/internal/config"
)

// Manager manages the aria2 daemon lifecycle
type Manager struct {
	endpoint   string
	configPath string
	cmd        *exec.Cmd
	mu         sync.Mutex
}

// NewManager creates a new aria2 daemon manager
func NewManager(endpoint string) *Manager {
	return &Manager{
		endpoint:   endpoint,
		configPath: config.GetDefaultConfigPath(),
	}
}

// IsRunning checks if aria2 daemon is running
func (m *Manager) IsRunning() (bool, error) {
	// Try to connect to RPC endpoint
	client := &http.Client{Timeout: 2 * time.Second}
	_, err := client.Get(m.endpoint)
	if err == nil {
		return true, nil
	}

	// Check if port is listening
	host, port, err := net.SplitHostPort(m.endpoint)
	if err != nil {
		return false, err
	}

	// Remove "http://" prefix if present
	if host == "" {
		host = "localhost"
	}

	address := net.JoinHostPort(host, port)
	conn, err := net.DialTimeout("tcp", address, 2*time.Second)
	if err == nil {
		conn.Close()
		return true, nil
	}

	return false, nil
}

// Start starts the aria2 daemon
func (m *Manager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if already running
	running, err := m.IsRunning()
	if err != nil {
		return fmt.Errorf("failed to check if aria2 is running: %w", err)
	}
	if running {
		return nil
	}

	// Ensure config exists
	if _, err := os.Stat(m.configPath); os.IsNotExist(err) {
		if err := config.GenerateDefaultConfig(m.configPath); err != nil {
			return fmt.Errorf("failed to generate config: %w", err)
		}
	}

	// Find aria2c executable
	aria2Path, err := exec.LookPath("aria2c")
	if err != nil {
		return fmt.Errorf("aria2c not found in PATH. Please install aria2:\n  macOS: brew install aria2\n  Ubuntu: sudo apt install aria2")
	}

	// Start daemon
	m.cmd = exec.Command(aria2Path,
		"--enable-rpc",
		"--rpc-listen-port=6800",
		"--conf-path="+m.configPath,
		"-d", filepath.Dir(m.configPath),
	)

	// Detach from parent process
	m.cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}

	if err := m.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start aria2 daemon: %w", err)
	}

	// Wait for RPC to be available
	if err := m.waitForReady(30 * time.Second); err != nil {
		return fmt.Errorf("aria2 did not become ready: %w", err)
	}

	return nil
}

// Stop stops the aria2 daemon
func (m *Manager) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.cmd == nil || m.cmd.Process == nil {
		return nil
	}

	if err := m.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		return fmt.Errorf("failed to stop aria2 daemon: %w", err)
	}

	m.cmd = nil
	return nil
}

// waitForReady waits for aria2 RPC to be ready
func (m *Manager) waitForReady(timeout time.Duration) error {
	client := &http.Client{Timeout: 1 * time.Second}
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		_, err := client.Get(m.endpoint)
		if err == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}

	return fmt.Errorf("timeout waiting for aria2 to be ready")
}

// EnsureStarted ensures aria2 is running, starting it if necessary
func (m *Manager) EnsureStarted() error {
	running, err := m.IsRunning()
	if err != nil {
		return err
	}

	if !running {
		return m.Start()
	}

	return nil
}
