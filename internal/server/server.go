package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"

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
	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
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