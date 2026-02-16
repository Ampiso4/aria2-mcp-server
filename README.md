# aria2 MCP Server

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![MCP](https://img.shields.io/badge/MCP-Protocol-orange.svg)](https://modelcontextprotocol.io/)

A Model Context Protocol (MCP) server that enables AI clients (like Claude Desktop) to manage downloads through [aria2](https://aria2.github.io/), the powerful multi-protocol download utility.

## Features

- 🚀 **Auto-start aria2 daemon** - Automatically starts and configures aria2 if not running
- 📥 **Download management** - Start, pause, resume, and remove downloads
- 📊 **Real-time monitoring** - Check download status, progress, and speed
- 🔐 **Authentication support** - HTTP headers, basic auth, cookies
- 📈 **Global statistics** - View overall download statistics
- ⚡ **High performance** - Leverages aria2's multi-threaded downloading
- 🎯 **Easy integration** - Works seamlessly with Claude Desktop and other MCP clients

## Available Tools

The server exposes 10 tools for managing downloads:

| Tool | Description |
|------|-------------|
| `ensure_aria2_ready` | Ensure aria2 daemon is running and ready |
| `get_aria2_status` | Check if aria2 daemon is running |
| `get_aria2_version` | Get aria2 version information |
| `download_file` | Download a file from a URL |
| `check_download_status` | Check the status of a download by GID |
| `pause_download` | Pause an active download |
| `resume_download` | Resume a paused download |
| `list_active_downloads` | List all active downloads |
| `remove_download` | Remove a download |
| `get_global_status` | Get global download statistics |

## Installation

### Prerequisites

1. **Install aria2**

```bash
# macOS
brew install aria2

# Ubuntu/Debian
sudo apt install aria2

# Fedora/RHEL
sudo dnf install aria2

# Arch Linux
sudo pacman -S aria2

# Windows
winget install aria2
```

2. **Install Go 1.21+** (if building from source)

Download from [golang.org](https://golang.org/dl/) or use your package manager.

### Build from Source

```bash
# Clone the repository
git clone https://github.com/ampisoa/alaivo-mcp-server.git
cd alaivo-mcp-server

# Build the MCP server
go build -o bin/mcp-server ./cmd/mcp-server

# (Optional) Install to /usr/local/bin
sudo cp bin/mcp-server /usr/local/bin/alaivo-mcp-server
```

### Configuration for Claude Desktop

Add the following to your Claude Desktop configuration file:

**macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`
**Windows**: `%APPDATA%/Claude/claude_desktop_config.json`
**Linux**: `~/.config/Claude/claude_desktop_config.json`

```json
{
  "mcpServers": {
    "aria2": {
      "command": "/path/to/alaivo-mcp-server/bin/mcp-server"
    }
  }
}
```

Replace `/path/to/alaivo-mcp-server/bin/mcp-server` with the actual path to your built binary.

### Verify Installation

1. Restart Claude Desktop
2. Ask Claude: "Check aria2 status"
3. You should see a response indicating aria2 is running

## Usage

### Basic Download

```
User: Download https://example.com/file.zip
```

Claude will:
- Start aria2 if not running
- Begin the download
- Return a GID (download ID) for tracking

### Check Download Status

```
User: Check download status for GID 2089b05ecca3d829
```

Returns:
- Current status (active/paused/complete)
- Progress (bytes downloaded / total bytes)
- Download speed

### Pause and Resume

```
User: Pause download 2089b05ecca3d829
User: Resume download 2089b05ecca3d829
```

### Download with Authentication

```
User: Download https://example.com/protected.zip with HTTP authentication
```

The server supports:
- HTTP Basic Authentication
- Custom headers (Authorization, Cookies, etc.)
- Custom User-Agent
- Referer headers

### List Active Downloads

```
User: List all active downloads
```

Shows all currently downloading files with their progress.

### Global Statistics

```
User: Show global download statistics
```

Displays:
- Number of active/waiting/stopped downloads
- Total download/upload speeds

## Development

### Project Structure

```
alaivo-mcp-server/
├── cmd/
│   └── mcp-server/          # Main entry point
│       └── main.go
├── internal/
│   ├── aria2/               # aria2 client and manager
│   │   ├── client.go        # JSON-RPC client
│   │   ├── manager.go       # Daemon lifecycle management
│   │   └── types.go         # Data structures
│   └── mcp/                 # MCP server implementation
│       ├── server.go        # MCP server setup
│       └── tools.go         # Tool handlers
├── tests/
│   └── integration_test.sh  # Integration tests
├── go.mod
├── go.sum
└── README.md
```

### Running Tests

```bash
# Run unit tests
go test ./...

# Run integration tests (requires aria2)
./tests/integration_test.sh
```

### Building

```bash
# Build for current platform
go build -o bin/mcp-server ./cmd/mcp-server

# Build for multiple platforms
GOOS=linux GOARCH=amd64 go build -o bin/mcp-server-linux-amd64 ./cmd/mcp-server
GOOS=windows GOARCH=amd64 go build -o bin/mcp-server-windows-amd64 ./cmd/mcp-server
GOOS=darwin GOARCH=amd64 go build -o bin/mcp-server-darwin-amd64 ./cmd/mcp-server
GOOS=darwin GOARCH=arm64 go build -o bin/mcp-server-darwin-arm64 ./cmd/mcp-server
```

### Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## Architecture

The server follows a clean architecture:

```
┌─────────────────┐
│  Claude Desktop │ (MCP Client)
└────────┬────────┘
         │ stdio (JSON-RPC)
┌────────▼────────┐
│   MCP Server    │ (Go SDK)
└────────┬────────┘
         │ HTTP (JSON-RPC)
┌────────▼────────┐
│   aria2 Daemon  │
└─────────────────┘
```

- **MCP Server**: Implements the Model Context Protocol, handles tool registration and execution
- **aria2 Manager**: Manages the aria2 daemon lifecycle (start, stop, health check)
- **aria2 Client**: Communicates with aria2 via JSON-RPC over HTTP

## Troubleshooting

### aria2 won't start

- Check if aria2 is installed: `which aria2c`
- Manually start aria2: `aria2c --enable-rpc --rpc-listen-port=6800`
- Check logs in Claude Desktop

### Downloads not starting

- Verify aria2 daemon is running: `curl http://localhost:6800/jsonrpc`
- Check if the URL is accessible
- Ensure you have write permissions in the download directory

### Connection issues

- The MCP server uses stdio transport for communication
- Ensure the binary path in your config is correct
- Restart Claude Desktop after updating the config

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [aria2](https://aria2.github.io/) - The powerful download utility
- [Model Context Protocol](https://modelcontextprotocol.io/) - The protocol that makes this possible
- [Anthropic](https://www.anthropic.com/) - Creator of Claude and MCP

## Support

- 📧 **Issues**: [GitHub Issues](https://github.com/ampisoa/alaivo-mcp-server/issues)
- 💬 **Discussions**: [GitHub Discussions](https://github.com/ampisoa/alaivo-mcp-server/discussions)
- 📖 **Documentation**: [Wiki](https://github.com/ampisoa/alaivo-mcp-server/wiki)

## Star History

[![Star History Chart](https://api.star-history.com/svg?repos=ampisoa/alaivo-mcp-server&type=Date)](https://star-history.com/#ampisoa/alaivo-mcp-server&Date)

---

Made with ❤️ by the community
