package mcp

import (
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// TextOf returns the text a tool answered: the texts of its content items in the
// order of the answer, each on a line of its own. Empty when nothing is answered
// or the answer carries no text
func TextOf(result *mcp.CallToolResult) string {
	if result == nil {
		return ""
	}

	var lines []string
	for _, content := range result.Content {
		if text, ok := content.(mcp.TextContent); ok {
			lines = append(lines, text.Text)
		}
	}
	return strings.Join(lines, "\n")
}
