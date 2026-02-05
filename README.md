# xiaohongshu-mcp

MCP (Model Context Protocol) server for Xiaohongshu (小红书)

## Setup

1. Install dependencies:
```bash
go mod tidy
```

2. Add cookies:
Copy your Xiaohongshu cookies to `cookies.json` in JSON format:
```json
{
  "cookies": [
    {
      "name": "acw_tc",
      "value": "...",
      "path": "/",
      "domain": ".xiaohongshu.com",
      "expires": "...",
      "httpOnly": true
    }
  ]
}
```

## Build

```bash
go build -o xiaohongshu-mcp main.go
```

## Run

```bash
./xiaohongshu-mcp
```

## Available Tools

- `search_notes` - Search for notes/posts on Xiaohongshu
- `get_user_notes` - Get notes for a specific user
- `get_note_detail` - Get detailed information about a note
- `health_check` - Check if the MCP server is running

## License

MIT
