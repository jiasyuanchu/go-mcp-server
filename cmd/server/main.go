package main

import (
	"log"
	"os"

	"github.com/jiasyuanchu/go-mcp-server/internal/server"
)

func main() {
	log.Println("Starting MCP Server...")
	
	// 建立新的MCP server實例
	mcpServer := server.New()
	
	// 啟動server
	if err := mcpServer.Start(); err != nil {
		log.Printf("Failed to start server: %v", err)
		os.Exit(1)
	}
}