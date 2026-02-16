# aria2 MCP Server Design

**Date:** 2025-02-16
**Status:** Approved
**Language:** Go

## Overview

An MCP (Model Context Protocol) server that enables AI clients (like Claude) to manage downloads through aria2. Users provide URLs to the AI, which downloads files in the background using aria2 and notifies when complete.

## Architecture

```
┌─────────────────┐      stdio/JSON-RPC      ┌──────────────────┐
│  AI (Claude)    │ ◄────────────────────────►│  MCP Server      │
└─────────────────┘                            │  (Go)            │
                                               └────────┬─────────┘
                                                        │
                                                        │ HTTP/JSON-RPC
                                                        │ (port 6800)
                                                        ▼
                                               ┌──────────────────┐
                                               │  aria2 Daemon    │
                                               │  (background)    │
                                               └────────┬─────────┘
                                                        │
                                                        │ downloads to
                                                        ▼
                                               ┌──────────────────┐
                                               │  File System     │
                                               │  ~/Downloads     │
                                               └──────────────────┘
```

## Key Design Decisions

### Communication Approach
- **RPC interface** with auto-setup
- MCP server assumes aria2 daemon is running (or starts it)
- Uses JSON-RPC over HTTP (port 6800)
- Downloads survive MCP server restarts

### Auto-Setup Features
Before AI tools can be used, the server automatically:
1. Checks if aria2c is installed
2. Checks if RPC daemon is running (port 6800)
3. Creates `~/.aria2/aria2.conf` with defaults if needed
4. Starts aria2 daemon in background
5. Verifies connection

## Project Structure

```
mcp-server-aria2/
├── cmd/
│   └── mcp-server/
│       └── main.go                 # Entry point, server init
├── internal/
│   ├── mcp/
│   │   ├── server.go              # MCP server setup
│   │   └── tools.go               # Tool registration & handlers
│   ├── aria2/
│   │   ├── client.go              # JSON-RPC client
│   │   ├── rpc.go                 # RPC method wrappers
│   │   └── manager.go             # Daemon lifecycle (start/stop/check)
│   └── config/
│       └── aria2.go               # Aria2 config generation
└── go.mod
```

## Tool Specifications

### Setup & Maintenance (3 tools)

#### 1. ensure_aria2_ready
```go
Input:  {}
Output: {
  running: bool,
  message: string,
  pid: int,
  port: int,
  version: string
}
```

#### 2. get_aria2_status
```go
Input:  {}
Output: {
  running: bool,
  pid: int,
  uptime_seconds: int,
  port: int
}
```

#### 3. get_aria2_version
```go
Input:  {}
Output: {
  version: string,
  enabled_features: []string
}
```

### Download Operations (7 tools)

#### 4. download_file
```go
Input: {
  url: string,
  dir?: string,              // aria2: --dir
  out?: string,              // aria2: --out (filename)
  header?: string,           // aria2: --header
  http_user?: string,        // aria2: --http-user
  http_passwd?: string,      // aria2: --http-passwd
  referer?: string,          // aria2: --referer
  user_agent?: string,       // aria2: --user-agent
  cookie?: []{               // Shorthand cookies
    name: string,
    value: string
  }
}
Output: {
  gid: string,
  status: string,
  message: string
}
```

#### 5. pause_download
```go
Input: {
  gid: string
}
Output: {
  gid: string,
  status: "paused",
  message: string
}
```

#### 6. resume_download
```go
Input: {
  gid: string
}
Output: {
  gid: string,
  status: "active",
  message: string
}
```

#### 7. check_download_status
```go
Input: {
  gid: string
}
Output: {
  gid: string,
  status: string,
  total_length: int64,
  completed_length: int64,
  download_speed: int64,
  error_code?: int,
  error_message?: string,
  files: []{
    path: string,
    length: int64,
    completed: bool
  }
}
```

#### 8. list_active_downloads
```go
Input: {}
Output: [{
  gid: string,
  status: string,
  total_length: int64,
  completed_length: int64,
  download_speed: int64,
  filename: string
}]
```

#### 9. remove_download
```go
Input: {
  gid: string,
  force?: bool
}
Output: {
  gid: string,
  removed: bool,
  message: string
}
```

#### 10. get_download_history
```go
Input: {
  limit?: int,
  offset?: int
}
Output: [{
  gid: string,
  status: string,
  total_length: int64,
  filename: string
}]
```

### Convenience Tools (2 tools)

#### 11. wait_for_download
```go
Input: {
  gid: string,
  timeout?: int  // seconds, default 300
}
Output: {
  gid: string,
  status: string,
  completed: bool,
  timed_out: bool,
  file_path: string
}
```

#### 12. get_global_status
```go
Input: {}
Output: {
  num_active: int,
  num_waiting: int,
  num_stopped: int,
  download_speed: int64,
  upload_speed: int64
}
```

## Data Flow

### Typical Download Workflow

```
User: "Download https://example.com/file.zip"

1. AI calls download_file(url)
   ├─ Internally calls ensure_aria2_ready()
2. ensure_aria2_ready()
   ├─ Check if aria2c installed
   ├─ Check if port 6800 listening
   ├─ If not running: start daemon with --enable-rpc
   └─ Return true/false
3. aria2Client.AddUri(url, options)
   ├─ JSON-RPC to http://localhost:6800/jsonrpc
   └─ Return GID
4. Return GID to AI
5. AI polls check_download_status(gid) every 2s
6. When complete: AI notifies user
   "✅ Download finished! Saved to ~/Downloads/file.zip"
```

## Error Handling

### aria2 Not Installed
```
Return: "aria2c not found in PATH"
Suggestions:
  - macOS: brew install aria2
  - Ubuntu: sudo apt install aria2
  - Windows: winget install aria2
```

### Credential Errors
**HTTP 401 Unauthorized:**
```
Return: "❌ Authentication failed (401 Unauthorized)"
Suggestions:
  • Add HTTP auth: {"http_user": "user", "http_passwd": "pass"}
  • Add Authorization header: {"header": "Authorization: Bearer TOKEN"}
  • Add cookies: {"header": "Cookie: session=xyz"}
```

**HTTP 403 Forbidden:**
```
Return: "❌ Access forbidden (403)"
Message: "Your credentials may be expired. Check Authorization header and cookies."
```

### Other Errors
- **Daemon won't start**: Check port 6800, config file, permissions
- **RPC connection lost**: Auto-restart daemon (max 3 attempts)
- **Invalid GID**: Return list of active downloads
- **Download errors**: Return specific error (404, timeout, disk full, etc.)

## aria2 RPC Integration

### JSON-RPC Format

**Add download with headers/auth:**
```json
{
  "jsonrpc": "2.0",
  "id": "1",
  "method": "aria2.addUri",
  "params": [
    ["http://example.com/file.zip"],
    {
      "dir": "/downloads",
      "out": "custom.zip",
      "header": ["Authorization: Bearer xyz123"],
      "http-user": "username",
      "http-passwd": "password"
    }
  ]
}
```

**Key aria2 options to support:**
- `dir` - Download directory
- `out` - Output filename
- `header` - HTTP headers (array)
- `http-user` / `http-passwd` - Basic auth
- `referer` - HTTP referer
- `user-agent` - Custom user agent
- `load-cookies` - Load cookies from file

### Cookie Handling

**Via header (simple):**
```
"header": ["Cookie: session=abc123; auth_token=xyz"]
```

**Via file (complex):**
```
1. Save cookies to temp file
2. Use "load-cookies": "/path/to/cookies.txt"
```

## Logging Strategy

- All errors go to `stderr` (MCP requirement for stdio transport)
- Structured logging: `{"level":"error", "msg":"...", "gid":"..."}`
- Never log to `stdout` (corrupts JSON-RPC protocol)

## Configuration

### Default aria2.conf (~/.aria2/aria2.conf)
```
# RPC settings
enable-rpc=true
rpc-listen-port=6800
rpc-allow-origin-all=true

# Download settings
dir=~/Downloads
max-connection-per-server=4
split=4
min-split-size=1M

# Continue partial downloads
continue=true

# Log
log=/dev/null
```

## Dependencies

**Go packages:**
- `github.com/modelcontextprotocol/sdk-go` - MCP SDK
- Standard library: `net/http`, `os/exec`, `encoding/json`

**External:**
- aria2c (must be installed or auto-installable)

## Next Steps

1. Initialize Go project with MCP SDK
2. Implement aria2 RPC client
3. Implement daemon manager (start/stop/check)
4. Register all 12 tools
5. Implement auto-configuration
6. Add comprehensive error handling
7. Test with Claude for Desktop
