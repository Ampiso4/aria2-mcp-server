package mcp

import (
	"context"
	"fmt"

	"github.com/ampisoa/alaivo-mcp-server/internal/aria2"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Compile-time check that Server implements required interfaces
var _ *aria2.Client = nil
var _ *aria2.Manager = nil

// handleEnsureAria2Ready ensures aria2 is running
func (s *Server) handleEnsureAria2Ready(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, any, error) {
	err := s.aria2Manager.EnsureStarted()
	if err != nil {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: fmt.Sprintf("Failed to start aria2: %v", err)},
			},
			IsError: true,
		}, nil, nil
	}

	version, _ := s.aria2Client.GetVersion()

	return &mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{
			&mcpsdk.TextContent{Text: fmt.Sprintf("aria2 is ready (version %s)", version.Version)},
		},
	}, nil, nil
}

// handleGetAria2Status returns aria2 daemon status
func (s *Server) handleGetAria2Status(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, any, error) {
	running, err := s.aria2Manager.IsRunning()
	if err != nil {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: fmt.Sprintf("Error checking status: %v", err)},
			},
			IsError: true,
		}, nil, nil
	}

	statusText := "not running"
	if running {
		statusText = "running"
	}

	return &mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{
			&mcpsdk.TextContent{Text: fmt.Sprintf("aria2 status: %s", statusText)},
		},
	}, nil, nil
}

// downloadFileArgs holds the arguments for download_file
type downloadFileArgs struct {
	URL        string `json:"url"`
	Dir        string `json:"dir,omitempty"`
	Out        string `json:"out,omitempty"`
	Header     string `json:"header,omitempty"`
	HTTPUser   string `json:"http_user,omitempty"`
	HTTPPasswd string `json:"http_passwd,omitempty"`
	Referer    string `json:"referer,omitempty"`
	UserAgent  string `json:"user_agent,omitempty"`
}

// handleDownloadFile starts a new download
func (s *Server) handleDownloadFile(ctx context.Context, req *mcpsdk.CallToolRequest, args downloadFileArgs) (*mcpsdk.CallToolResult, any, error) {
	// Ensure aria2 is running
	if err := s.aria2Manager.EnsureStarted(); err != nil {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: fmt.Sprintf("Failed to start aria2: %v", err)},
			},
			IsError: true,
		}, nil, nil
	}

	// Validate URL
	if args.URL == "" {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: "Error: 'url' parameter is required"},
			},
			IsError: true,
		}, nil, nil
	}

	// Build options
	options := make(map[string]interface{})

	if args.Dir != "" {
		options["dir"] = args.Dir
	}

	if args.Out != "" {
		options["out"] = args.Out
	}

	if args.Header != "" {
		options["header"] = []string{args.Header}
	}

	if args.HTTPUser != "" {
		options["http-user"] = args.HTTPUser
	}

	if args.HTTPPasswd != "" {
		options["http-passwd"] = args.HTTPPasswd
	}

	if args.Referer != "" {
		options["referer"] = args.Referer
	}

	if args.UserAgent != "" {
		options["user-agent"] = args.UserAgent
	}

	// Start download
	gid, err := s.aria2Client.AddUri(args.URL, options)
	if err != nil {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: fmt.Sprintf("Failed to start download: %v", err)},
			},
			IsError: true,
		}, nil, nil
	}

	return &mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{
			&mcpsdk.TextContent{Text: fmt.Sprintf("Download started (GID: %s)", gid)},
		},
	}, nil, nil
}

// gidArgs holds the arguments for tools that need a GID
type gidArgs struct {
	GID string `json:"gid"`
}

// handleCheckDownloadStatus checks download status
func (s *Server) handleCheckDownloadStatus(ctx context.Context, req *mcpsdk.CallToolRequest, args gidArgs) (*mcpsdk.CallToolResult, any, error) {
	if args.GID == "" {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: "Error: 'gid' parameter is required"},
			},
			IsError: true,
		}, nil, nil
	}

	status, err := s.aria2Client.GetStatus(args.GID)
	if err != nil {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: fmt.Sprintf("Failed to get status: %v", err)},
			},
			IsError: true,
		}, nil, nil
	}

	// Format status
	statusText := fmt.Sprintf(
		"GID: %s\nStatus: %s\nProgress: %d / %d bytes\nSpeed: %d bytes/sec",
		status.GID,
		status.Status,
		status.CompletedLength,
		status.TotalLength,
		status.DownloadSpeed,
	)

	// Check for credential errors
	if status.ErrorCode == 12 { // HTTP 401 Unauthorized
		statusText += "\n\n❌ Authentication failed (401 Unauthorized)\n\nThis download requires credentials. You can provide:\n• HTTP auth: {\"http_user\": \"user\", \"http_passwd\": \"pass\"}\n• Authorization header: {\"header\": \"Authorization: Bearer TOKEN\"}\n• Cookies: {\"header\": \"Cookie: session=xyz\"}"
	} else if status.ErrorCode == 13 { // HTTP 403 Forbidden
		statusText += "\n\n❌ Access forbidden (403)\n\nYour credentials may be expired or insufficient. Check Authorization header and cookies."
	}

	return &mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{
			&mcpsdk.TextContent{Text: statusText},
		},
	}, nil, nil
}

// handlePauseDownload pauses a download
func (s *Server) handlePauseDownload(ctx context.Context, req *mcpsdk.CallToolRequest, args gidArgs) (*mcpsdk.CallToolResult, any, error) {
	if args.GID == "" {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: "Error: 'gid' parameter is required"},
			},
			IsError: true,
		}, nil, nil
	}

	gid, err := s.aria2Client.Pause(args.GID)
	if err != nil {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: fmt.Sprintf("Failed to pause download: %v", err)},
			},
			IsError: true,
		}, nil, nil
	}

	return &mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{
			&mcpsdk.TextContent{Text: fmt.Sprintf("Download paused (GID: %s)", gid)},
		},
	}, nil, nil
}

// handleResumeDownload resumes a paused download
func (s *Server) handleResumeDownload(ctx context.Context, req *mcpsdk.CallToolRequest, args gidArgs) (*mcpsdk.CallToolResult, any, error) {
	if args.GID == "" {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: "Error: 'gid' parameter is required"},
			},
			IsError: true,
		}, nil, nil
	}

	gid, err := s.aria2Client.Unpause(args.GID)
	if err != nil {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: fmt.Sprintf("Failed to resume download: %v", err)},
			},
			IsError: true,
		}, nil, nil
	}

	return &mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{
			&mcpsdk.TextContent{Text: fmt.Sprintf("Download resumed (GID: %s)", gid)},
		},
	}, nil, nil
}

// handleListActiveDownloads lists active downloads
func (s *Server) handleListActiveDownloads(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, any, error) {
	downloads, err := s.aria2Client.TellActive()
	if err != nil {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: fmt.Sprintf("Failed to list downloads: %v", err)},
			},
			IsError: true,
		}, nil, nil
	}

	if len(downloads) == 0 {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: "No active downloads"},
			},
		}, nil, nil
	}

	text := "Active downloads:\n\n"
	for _, dl := range downloads {
		text += fmt.Sprintf("- GID: %s, Status: %s, Progress: %d / %d bytes\n",
			dl.GID, dl.Status, dl.CompletedLength, dl.TotalLength)
	}

	return &mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{
			&mcpsdk.TextContent{Text: text},
		},
	}, nil, nil
}

// handleRemoveDownload removes a download
func (s *Server) handleRemoveDownload(ctx context.Context, req *mcpsdk.CallToolRequest, args gidArgs) (*mcpsdk.CallToolResult, any, error) {
	if args.GID == "" {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: "Error: 'gid' parameter is required"},
			},
			IsError: true,
		}, nil, nil
	}

	gid, err := s.aria2Client.Remove(args.GID)
	if err != nil {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: fmt.Sprintf("Failed to remove download: %v", err)},
			},
			IsError: true,
		}, nil, nil
	}

	return &mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{
			&mcpsdk.TextContent{Text: fmt.Sprintf("Download removed (GID: %s)", gid)},
		},
	}, nil, nil
}

// handleGetGlobalStatus returns global statistics
func (s *Server) handleGetGlobalStatus(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, any, error) {
	stat, err := s.aria2Client.GetGlobalStat()
	if err != nil {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: fmt.Sprintf("Failed to get global status: %v", err)},
			},
			IsError: true,
		}, nil, nil
	}

	text := fmt.Sprintf(
		"Global Status:\nActive: %s\nWaiting: %s\nStopped: %s\nDownload Speed: %s\nUpload Speed: %s",
		stat.NumActive,
		stat.NumWaiting,
		stat.NumStopped,
		stat.DownloadSpeed,
		stat.UploadSpeed,
	)

	return &mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{
			&mcpsdk.TextContent{Text: text},
		},
	}, nil, nil
}

// handleGetAria2Version returns aria2 version
func (s *Server) handleGetAria2Version(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, any, error) {
	version, err := s.aria2Client.GetVersion()
	if err != nil {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: fmt.Sprintf("Failed to get version: %v", err)},
			},
			IsError: true,
		}, nil, nil
	}

	text := fmt.Sprintf("aria2 version: %s\nEnabled features: %v",
		version.Version, version.EnabledFeatures)

	return &mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{
			&mcpsdk.TextContent{Text: text},
		},
	}, nil, nil
}
