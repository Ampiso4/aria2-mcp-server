package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/ampisoa/alaivo-mcp-server/internal/mcp"
)

func main() {
	ctx := context.Background()
	server := mcp.NewServer()

	if err := server.Start(ctx, os.Stdin, os.Stdout); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	fmt.Println("aria2 MCP Server started successfully")
}
