package mcp

import (
	"context"
	"log"
	"os"

	"github.com/ampisoa/alaivo-mcp-server/internal/aria2"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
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

// RunServer starts the MCP server
func RunServer(ctx context.Context) error {
	server := NewServer()

	// Ensure aria2 is running before starting MCP server
	if err := server.aria2Manager.EnsureStarted(); err != nil {
		return err
	}

	log.SetOutput(os.Stderr) // Ensure logging goes to stderr, not stdout

	// Create MCP server instance
	mcpServer := mcpsdk.NewServer(&mcpsdk.Implementation{
		Name:    "aria2",
		Version: "1.0.0",
	}, nil)

	// Register tools
	registerTools(mcpServer, server)

	// Run server with stdio transport
	log.Printf("aria2 MCP server starting on stdio transport")
	return mcpServer.Run(ctx, &mcpsdk.StdioTransport{})
}

// registerTools registers all tools with the MCP server
func registerTools(mcpServer *mcpsdk.Server, server *Server) {
	// Register ensure_aria2_ready tool
	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "ensure_aria2_ready",
		Description: "Ensure aria2 daemon is running and ready",
	}, func(ctx context.Context, req *mcpsdk.CallToolRequest, args struct{}) (*mcpsdk.CallToolResult, any, error) {
		return server.handleEnsureAria2Ready(ctx, req)
	})

	// Register get_aria2_status tool
	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "get_aria2_status",
		Description: "Check if aria2 daemon is running",
	}, func(ctx context.Context, req *mcpsdk.CallToolRequest, args struct{}) (*mcpsdk.CallToolResult, any, error) {
		return server.handleGetAria2Status(ctx, req)
	})

	// Register get_aria2_version tool
	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "get_aria2_version",
		Description: "Get aria2 version information",
	}, func(ctx context.Context, req *mcpsdk.CallToolRequest, args struct{}) (*mcpsdk.CallToolResult, any, error) {
		return server.handleGetAria2Version(ctx, req)
	})

	// Register download_file tool
	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "download_file",
		Description: "Download a file from a URL",
	}, func(ctx context.Context, req *mcpsdk.CallToolRequest, args downloadFileArgs) (*mcpsdk.CallToolResult, any, error) {
		return server.handleDownloadFile(ctx, req, args)
	})

	// Register check_download_status tool
	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "check_download_status",
		Description: "Check the status of a download by GID",
	}, func(ctx context.Context, req *mcpsdk.CallToolRequest, args gidArgs) (*mcpsdk.CallToolResult, any, error) {
		return server.handleCheckDownloadStatus(ctx, req, args)
	})

	// Register pause_download tool
	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "pause_download",
		Description: "Pause an active download",
	}, func(ctx context.Context, req *mcpsdk.CallToolRequest, args gidArgs) (*mcpsdk.CallToolResult, any, error) {
		return server.handlePauseDownload(ctx, req, args)
	})

	// Register resume_download tool
	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "resume_download",
		Description: "Resume a paused download",
	}, func(ctx context.Context, req *mcpsdk.CallToolRequest, args gidArgs) (*mcpsdk.CallToolResult, any, error) {
		return server.handleResumeDownload(ctx, req, args)
	})

	// Register list_active_downloads tool
	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "list_active_downloads",
		Description: "List all active downloads",
	}, func(ctx context.Context, req *mcpsdk.CallToolRequest, args struct{}) (*mcpsdk.CallToolResult, any, error) {
		return server.handleListActiveDownloads(ctx, req)
	})

	// Register remove_download tool
	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "remove_download",
		Description: "Remove a download",
	}, func(ctx context.Context, req *mcpsdk.CallToolRequest, args gidArgs) (*mcpsdk.CallToolResult, any, error) {
		return server.handleRemoveDownload(ctx, req, args)
	})

	// Register get_global_status tool
	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "get_global_status",
		Description: "Get global download statistics",
	}, func(ctx context.Context, req *mcpsdk.CallToolRequest, args struct{}) (*mcpsdk.CallToolResult, any, error) {
		return server.handleGetGlobalStatus(ctx, req)
	})
}
