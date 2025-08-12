package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"

	"github.com/jiasyuanchu/go-mcp-server/internal/types"
)

// MCPServer represents the MCP server
type MCPServer struct {
	tools []types.Tool
}

// New creates a new MCP server instance
func New() *MCPServer {
	return &MCPServer{
		tools: []types.Tool{
			{
				Name:        "echo",
				Description: "Echo back the input text",
				InputSchema: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"text": map[string]interface{}{
							"type":        "string",
							"description": "Text to echo back",
						},
					},
					"required": []string{"text"},
				},
			},
			{
				Name:        "list_directory",
				Description: "List contents of a directory",
				InputSchema: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"path": map[string]interface{}{
							"type":        "string",
							"description": "Directory path to list",
						},
					},
					"required": []string{"path"},
				},
			},
			{
				Name:        "read_file",
				Description: "Read contents of a text file",
				InputSchema: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"path": map[string]interface{}{
							"type":        "string",
							"description": "File path to read",
						},
					},
					"required": []string{"path"},
				},
			},
		},
	}
}

// Start begins listening for MCP requests on stdin
func (s *MCPServer) Start() error {
	log.Println("MCP Server started, listening on stdin...")

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		if err := s.handleRequest(line); err != nil {
			log.Printf("Error handling request: %v", err)
		}
	}

	return scanner.Err()
}

// handleRequest processes incoming MCP requests
func (s *MCPServer) handleRequest(requestLine string) error {
	var request types.MCPRequest
	if err := json.Unmarshal([]byte(requestLine), &request); err != nil {
		return fmt.Errorf("failed to parse request: %w", err)
	}

	var response types.MCPResponse
	response.ID = request.ID

	switch request.Method {
	case "tools/list":
		response.Result = types.ToolListResult{Tools: s.tools}
	case "tools/call":
		result, err := s.callTool(request.Params)
		if err != nil {
			response.Error = &types.MCPError{
				Code:    -1,
				Message: err.Error(),
			}
		} else {
			response.Result = result
		}
	default:
		response.Error = &types.MCPError{
			Code:    -32601,
			Message: fmt.Sprintf("Method not found: %s", request.Method),
		}
	}

	return s.sendResponse(response)
}

// callTool executes a tool call
func (s *MCPServer) callTool(params interface{}) (interface{}, error) {
	paramsMap, ok := params.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid params format")
	}

	name, ok := paramsMap["name"].(string)
	if !ok {
		return nil, fmt.Errorf("tool name is required")
	}

	arguments, _ := paramsMap["arguments"].(map[string]interface{})

	switch name {
	case "echo":
		return s.handleEcho(arguments)
	case "list_directory":
		return s.handleListDirectory(arguments)
	case "read_file":
		return s.handleReadFile(arguments)
	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}

// handleEcho handles the echo tool
func (s *MCPServer) handleEcho(arguments map[string]interface{}) (interface{}, error) {
	text, ok := arguments["text"].(string)
	if !ok {
		return nil, fmt.Errorf("text parameter is required")
	}
	return map[string]interface{}{
		"content": []map[string]interface{}{
			{
				"type": "text",
				"text": fmt.Sprintf("Echo: %s", text),
			},
		},
	}, nil
}

// handleListDirectory handles the list_directory tool
func (s *MCPServer) handleListDirectory(arguments map[string]interface{}) (interface{}, error) {
	path, ok := arguments["path"].(string)
	if !ok {
		return nil, fmt.Errorf("path parameter is required")
	}

	// security check
	if !filepath.IsAbs(path) {
		wd, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("failed to get working directory: %w", err)
		}
		path = filepath.Join(wd, path)
	}

	files, err := ioutil.ReadDir(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}

	var fileList []string
	for _, file := range files {
		fileInfo := file.Name()
		if file.IsDir() {
			fileInfo += "/"
		}
		fileList = append(fileList, fileInfo)
	}

	return map[string]interface{}{
		"content": []map[string]interface{}{
			{
				"type": "text",
				"text": fmt.Sprintf("Directory listing for %s:\n%s", path, fmt.Sprintf("%v", fileList)),
			},
		},
	}, nil
}

// handleReadFile handles the read_file tool
func (s *MCPServer) handleReadFile(arguments map[string]interface{}) (interface{}, error) {
	path, ok := arguments["path"].(string)
	if !ok {
		return nil, fmt.Errorf("path parameter is required")
	}

	// 安全檢查：確保路徑是絕對路徑或相對於當前目錄
	if !filepath.IsAbs(path) {
		wd, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("failed to get working directory: %w", err)
		}
		path = filepath.Join(wd, path)
	}

	content, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return map[string]interface{}{
		"content": []map[string]interface{}{
			{
				"type": "text",
				"text": fmt.Sprintf("File: %s\n\nContent:\n%s", path, string(content)),
			},
		},
	}, nil
}

// sendResponse sends a response to stdout
func (s *MCPServer) sendResponse(response types.MCPResponse) error {
	responseJSON, err := json.Marshal(response)
	if err != nil {
		return fmt.Errorf("failed to marshal response: %w", err)
	}

	fmt.Println(string(responseJSON))
	return nil
}
