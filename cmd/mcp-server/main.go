package main

import (
	"context"
	"log"

	"github.com/ampisoa/alaivo-mcp-server/internal/mcp"
)

func main() {
	ctx := context.Background()

	// Create and run MCP server
	if err := mcp.RunServer(ctx); err != nil {
		log.Fatalf("Failed to start MCP server: %v", err)
	}
}
