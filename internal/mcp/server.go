package mcp

import (
	"context"
	"fmt"
	"io"

	"github.com/ampisoa/alaivo-mcp-server/internal/aria2"
)

// Server represents the MCP server
type Server struct {
	aria2Manager *aria2.Manager
	aria2Client  *aria2.Client
}

// NewServer creates a new MCP server
func NewServer() *Server {
	endpoint := "http://localhost:6800/jsonrpc"
	return &Server{
		aria2Manager: aria2.NewManager(endpoint),
		aria2Client:  aria2.NewClient(endpoint),
	}
}

// Start starts the MCP server
func (s *Server) Start(ctx context.Context, stdin io.Reader, stdout io.Writer) error {
	// Ensure aria2 is running
	if err := s.aria2Manager.EnsureStarted(); err != nil {
		return fmt.Errorf("failed to start aria2: %w", err)
	}

	// TODO: Initialize MCP server and register tools
	fmt.Fprintf(stdout, "aria2 MCP Server started\n")

	return nil
}
