# aria2 MCP Server

An MCP (Model Context Protocol) server that enables AI clients to manage downloads through aria2.

## Features

- Auto-start aria2 daemon if not running
- Download files from URLs
- Pause and resume downloads
- Check download status
- Support for authentication (HTTP headers, cookies)
- List active downloads
- Global statistics

## Installation

### Prerequisites

1. Install aria2:
```bash
# macOS
brew install aria2

# Ubuntu/Debian
sudo apt install aria2

# Windows
winget install aria2
```

2. Build the MCP server:
```bash
go build -o bin/mcp-server ./cmd/mcp-server
```

### Configuration for Claude Desktop

Add to `~/Library/Application Support/Claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "aria2": {
      "command": "/path/to/alaivo-mcp-server/bin/mcp-server"
    }
  }
}
```

## Usage

### Start a download

```
User: Download https://example.com/file.zip
```

### Check status

```
User: Check download status for GID 2089b05ecca3d829
```

### Pause/resume

```
User: Pause download 2089b05ecca3d829
User: Resume download 2089b05ecca3d829
```

### Download with authentication

```
User: Download https://example.com/protected.zip with headers:
Authorization: Bearer YOUR_TOKEN
```

## Development

### Run tests

```bash
go test ./...
```

### Run integration tests

```bash
./tests/integration_test.sh
```

## License

MIT
