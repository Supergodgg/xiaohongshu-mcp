package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type MCPRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type MCPResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{}  `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *MCPError   `json:"error,omitempty"`
}

type MCPError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

var baseURL = "https://www.xiaohongshu.com"
var cookiesFile = "cookies.json"

// Read cookies from file
func loadCookies() ([]*http.Cookie, error) {
	data, err := os.ReadFile(cookiesFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read cookies file: %v", err)
	}

	var cookies []*http.Cookie
	if err := json.Unmarshal(data, &cookies); err != nil {
		// Try parsing as raw cookie string
		cookieStr := string(data)
		cookies = make([]*http.Cookie, 0)
		parts := strings.Split(cookieStr, ";")
		for _, part := range parts {
			kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
			if len(kv) == 2 {
				cookies = append(cookies, &http.Cookie{
					Name:  kv[0],
					Value: kv[1],
				})
			}
		}
	}
	return cookies, nil
}

// Make HTTP request with cookies
func makeRequest(client *http.Client, reqURL string) ([]byte, error) {
	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, err
	}

	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

// Search notes on Xiaohongshu
func searchNotes(keyword string) ([]byte, error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	searchURL := fmt.Sprintf("%s/api/sns/web/v1/search/notes?keyword=%s", baseURL, url.QueryEscape(keyword))
	return makeRequest(client, searchURL)
}

// Get user notes
func getUserNotes(userID string) ([]byte, error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	notesURL := fmt.Sprintf("%s/api/sns/web/v1/user/profile/notes?user_id=%s", baseURL, userID)
	return makeRequest(client, notesURL)
}

// Get note detail
func getNoteDetail(noteID string) ([]byte, error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	detailURL := fmt.Sprintf("%s/api/sns/web/v1/notes/%s", baseURL, noteID)
	return makeRequest(client, detailURL)
}

// Health check
func healthCheck() map[string]interface{} {
	return map[string]interface{}{
		"status":    "ok",
		"cookies":   len(cookies),
		"timestamp": time.Now().Format(time.RFC3339),
	}
}

var cookies []*http.Cookie

func main() {
	// Load cookies
	var err error
	cookies, err = loadCookies()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: %v\n", err)
		fmt.Fprintln(os.Stderr, "MCP server will start but authentication may fail")
	} else {
		fmt.Fprintf(os.Stderr, "Loaded %d cookies\n", len(cookies))
	}

	// MCP tools definition
	tools := []map[string]interface{}{
		{
			"name":        "search_notes",
			"description": "Search for notes/posts on Xiaohongshu",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"keyword": map[string]interface{}{
						"type":        "string",
						"description": "Search keyword",
					},
				},
				"required": []string{"keyword"},
			},
		},
		{
			"name":        "get_user_notes",
			"description": "Get notes for a specific user",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"user_id": map[string]interface{}{
						"type":        "string",
						"description": "User ID",
					},
				},
				"required": []string{"user_id"},
			},
		},
		{
			"name":        "get_note_detail",
			"description": "Get detailed information about a specific note",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"note_id": map[string]interface{}{
						"type":        "string",
						"description": "Note ID",
					},
				},
				"required": []string{"note_id"},
			},
		},
		{
			"name":        "health_check",
			"description": "Check if the MCP server is running",
			"inputSchema": map[string]interface{}{
				"type": "object",
			},
		},
	}

	// Send tools list to client
	initResponse := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      nil,
		"result": map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"serverInfo": map[string]interface{}{
				"name":    "xiaohongshu-mcp",
				"version": "1.0.0",
			},
			"tools": tools,
		},
	}
	initBytes, _ := json.Marshal(initResponse)
	fmt.Println(string(initBytes))

	// Read requests from stdin
	decoder := json.NewDecoder(os.Stdin)
	for {
		var req MCPRequest
		if err := decoder.Decode(&req); err != nil {
			break
		}

		var result interface{}
		var errMsg string

		switch req.Method {
		case "tools/call":
			var params map[string]interface{}
			json.Unmarshal(req.Params, &params)
			
			toolName := ""
			if name, ok := params["name"].(string); ok {
				toolName = name
			}
			
			arguments := map[string]interface{}{}
			if args, ok := params["arguments"].(map[string]interface{}); ok {
				arguments = args
			}

			switch toolName {
			case "search_notes":
				if keyword, ok := arguments["keyword"].(string); ok {
					data, err := searchNotes(keyword)
					if err != nil {
						errMsg = err.Error()
					} else {
						result = map[string]interface{}{
							"content": []map[string]interface{}{
								{
									"type": "text",
									"text": string(data),
								},
							},
						}
					}
				}
			case "get_user_notes":
				if userID, ok := arguments["user_id"].(string); ok {
					data, err := getUserNotes(userID)
					if err != nil {
						errMsg = err.Error()
					} else {
						result = map[string]interface{}{
							"content": []map[string]interface{}{
								{
									"type": "text",
									"text": string(data),
								},
							},
						}
					}
				}
			case "get_note_detail":
				if noteID, ok := arguments["note_id"].(string); ok {
					data, err := getNoteDetail(noteID)
					if err != nil {
						errMsg = err.Error()
					} else {
						result = map[string]interface{}{
							"content": []map[string]interface{}{
								{
									"type": "text",
									"text": string(data),
								},
							},
						}
					}
				}
			case "health_check":
				result = map[string]interface{}{
					"content": []map[string]interface{}{
						{
							"type": "text",
							"text": fmt.Sprintf("%s", healthCheck()),
						},
					},
				}
			default:
				errMsg = fmt.Sprintf("unknown tool: %s", toolName)
			}

		case "notifications/initialized":
			continue
		default:
			errMsg = fmt.Sprintf("unknown method: %s", req.Method)
		}

		response := MCPResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
		}

		if errMsg != "" {
			response.Error = &MCPError{
				Code:    -32000,
				Message: errMsg,
			}
		} else {
			response.Result = result
		}

		respBytes, _ := json.Marshal(response)
		fmt.Println(string(respBytes))
	}
}
