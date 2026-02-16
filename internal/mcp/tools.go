package mcp

import (
	"context"
	"fmt"

	"github.com/ampisoa/alaivo-mcp-server/internal/aria2"
)

// Compile-time check that Server implements required interfaces
var _ *aria2.Client = nil
var _ *aria2.Manager = nil


// ToolInput represents input parameters for tools
type ToolInput map[string]interface{}

// ToolOutput represents output from tools
type ToolOutput struct {
	Content []ContentItem `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

// ContentItem represents a content item in tool output
type ContentItem struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// handleEnsureAria2Ready ensures aria2 is running
func (s *Server) handleEnsureAria2Ready(ctx context.Context, input ToolInput) (*ToolOutput, error) {
	err := s.aria2Manager.EnsureStarted()
	if err != nil {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: fmt.Sprintf("Failed to start aria2: %v", err),
			}},
			IsError: true,
		}, nil
	}

	version, _ := s.aria2Client.GetVersion()

	return &ToolOutput{
		Content: []ContentItem{{
			Type: "text",
			Text: fmt.Sprintf("aria2 is ready (version %s)", version.Version),
		}},
	}, nil
}

// handleGetAria2Status returns aria2 daemon status
func (s *Server) handleGetAria2Status(ctx context.Context, input ToolInput) (*ToolOutput, error) {
	running, err := s.aria2Manager.IsRunning()
	if err != nil {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: fmt.Sprintf("Error checking status: %v", err),
			}},
			IsError: true,
		}, nil
	}

	statusText := "not running"
	if running {
		statusText = "running"
	}

	return &ToolOutput{
		Content: []ContentItem{{
			Type: "text",
			Text: fmt.Sprintf("aria2 status: %s", statusText),
		}},
	}, nil
}

// handleDownloadFile starts a new download
func (s *Server) handleDownloadFile(ctx context.Context, input ToolInput) (*ToolOutput, error) {
	// Ensure aria2 is running
	if err := s.aria2Manager.EnsureStarted(); err != nil {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: fmt.Sprintf("Failed to start aria2: %v", err),
			}},
		}, nil
	}

	// Extract URL
	url, ok := input["url"].(string)
	if !ok {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: "Error: 'url' parameter is required",
			}},
			IsError: true,
		}, nil
	}

	// Build options
	options := make(map[string]interface{})

	if dir, ok := input["dir"].(string); ok {
		options["dir"] = dir
	}

	if out, ok := input["out"].(string); ok {
		options["out"] = out
	}

	if header, ok := input["header"].(string); ok {
		options["header"] = []string{header}
	}

	if httpUser, ok := input["http_user"].(string); ok {
		options["http-user"] = httpUser
	}

	if httpPasswd, ok := input["http_passwd"].(string); ok {
		options["http-passwd"] = httpPasswd
	}

	if referer, ok := input["referer"].(string); ok {
		options["referer"] = referer
	}

	if userAgent, ok := input["user_agent"].(string); ok {
		options["user-agent"] = userAgent
	}

	// Start download
	gid, err := s.aria2Client.AddUri(url, options)
	if err != nil {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: fmt.Sprintf("Failed to start download: %v", err),
			}},
			IsError: true,
		}, nil
	}

	return &ToolOutput{
		Content: []ContentItem{{
			Type: "text",
			Text: fmt.Sprintf("Download started (GID: %s)", gid),
		}},
	}, nil
}

// handleCheckDownloadStatus checks download status
func (s *Server) handleCheckDownloadStatus(ctx context.Context, input ToolInput) (*ToolOutput, error) {
	gid, ok := input["gid"].(string)
	if !ok {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: "Error: 'gid' parameter is required",
			}},
			IsError: true,
		}, nil
	}

	status, err := s.aria2Client.GetStatus(gid)
	if err != nil {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: fmt.Sprintf("Failed to get status: %v", err),
			}},
			IsError: true,
		}, nil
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

	return &ToolOutput{
		Content: []ContentItem{{
			Type: "text",
			Text: statusText,
		}},
	}, nil
}

// handlePauseDownload pauses a download
func (s *Server) handlePauseDownload(ctx context.Context, input ToolInput) (*ToolOutput, error) {
	gid, ok := input["gid"].(string)
	if !ok {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: "Error: 'gid' parameter is required",
			}},
			IsError: true,
		}, nil
	}

	gid, err := s.aria2Client.Pause(gid)
	if err != nil {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: fmt.Sprintf("Failed to pause download: %v", err),
			}},
			IsError: true,
		}, nil
	}

	return &ToolOutput{
		Content: []ContentItem{{
			Type: "text",
			Text: fmt.Sprintf("Download paused (GID: %s)", gid),
		}},
	}, nil
}

// handleResumeDownload resumes a paused download
func (s *Server) handleResumeDownload(ctx context.Context, input ToolInput) (*ToolOutput, error) {
	gid, ok := input["gid"].(string)
	if !ok {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: "Error: 'gid' parameter is required",
			}},
			IsError: true,
		}, nil
	}

	gid, err := s.aria2Client.Unpause(gid)
	if err != nil {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: fmt.Sprintf("Failed to resume download: %v", err),
			}},
			IsError: true,
		}, nil
	}

	return &ToolOutput{
		Content: []ContentItem{{
			Type: "text",
			Text: fmt.Sprintf("Download resumed (GID: %s)", gid),
		}},
	}, nil
}

// handleListActiveDownloads lists active downloads
func (s *Server) handleListActiveDownloads(ctx context.Context, input ToolInput) (*ToolOutput, error) {
	downloads, err := s.aria2Client.TellActive()
	if err != nil {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: fmt.Sprintf("Failed to list downloads: %v", err),
			}},
			IsError: true,
		}, nil
	}

	if len(downloads) == 0 {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: "No active downloads",
			}},
		}, nil
	}

	text := "Active downloads:\n\n"
	for _, dl := range downloads {
		text += fmt.Sprintf("- GID: %s, Status: %s, Progress: %d / %d bytes\n",
			dl.GID, dl.Status, dl.CompletedLength, dl.TotalLength)
	}

	return &ToolOutput{
		Content: []ContentItem{{
			Type: "text",
			Text: text,
		}},
	}, nil
}

// handleRemoveDownload removes a download
func (s *Server) handleRemoveDownload(ctx context.Context, input ToolInput) (*ToolOutput, error) {
	gid, ok := input["gid"].(string)
	if !ok {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: "Error: 'gid' parameter is required",
			}},
			IsError: true,
		}, nil
	}

	gid, err := s.aria2Client.Remove(gid)
	if err != nil {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: fmt.Sprintf("Failed to remove download: %v", err),
			}},
			IsError: true,
		}, nil
	}

	return &ToolOutput{
		Content: []ContentItem{{
			Type: "text",
			Text: fmt.Sprintf("Download removed (GID: %s)", gid),
		}},
	}, nil
}

// handleGetGlobalStatus returns global statistics
func (s *Server) handleGetGlobalStatus(ctx context.Context, input ToolInput) (*ToolOutput, error) {
	stat, err := s.aria2Client.GetGlobalStat()
	if err != nil {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: fmt.Sprintf("Failed to get global status: %v", err),
			}},
			IsError: true,
		}, nil
	}

	text := fmt.Sprintf(
		"Global Status:\nActive: %s\nWaiting: %s\nStopped: %s\nDownload Speed: %s\nUpload Speed: %s",
		stat.NumActive,
		stat.NumWaiting,
		stat.NumStopped,
		stat.DownloadSpeed,
		stat.UploadSpeed,
	)

	return &ToolOutput{
		Content: []ContentItem{{
			Type: "text",
			Text: text,
		}},
	}, nil
}

// handleGetAria2Version returns aria2 version
func (s *Server) handleGetAria2Version(ctx context.Context, input ToolInput) (*ToolOutput, error) {
	version, err := s.aria2Client.GetVersion()
	if err != nil {
		return &ToolOutput{
			Content: []ContentItem{{
				Type: "text",
				Text: fmt.Sprintf("Failed to get version: %v", err),
			}},
			IsError: true,
		}, nil
	}

	text := fmt.Sprintf("aria2 version: %s\nEnabled features: %v",
		version.Version, version.EnabledFeatures)

	return &ToolOutput{
		Content: []ContentItem{{
			Type: "text",
			Text: text,
		}},
	}, nil
}
