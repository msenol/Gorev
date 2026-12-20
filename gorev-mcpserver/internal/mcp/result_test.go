package mcp

import (
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
)

// TestTextOf pins what the text of an answer is: every text item on a line, in
// order, and nothing of an answer that carries no text
func TestTextOf(t *testing.T) {
	image := mcp.ImageContent{Type: "image", Data: "not a text"}

	tests := []struct {
		name   string
		result *mcp.CallToolResult
		want   string
	}{
		{name: "no result", result: nil, want: ""},
		{name: "no content", result: &mcp.CallToolResult{}, want: ""},
		{name: "one text", result: mcp.NewToolResultText("first line\nsecond line"), want: "first line\nsecond line"},
		{name: "a text after an image", result: &mcp.CallToolResult{Content: []interface{}{image, mcp.TextContent{Type: "text", Text: "after"}}}, want: "after"},
		{
			name: "two texts",
			want: "first\nsecond",
			result: &mcp.CallToolResult{Content: []interface{}{
				mcp.TextContent{Type: "text", Text: "first"},
				mcp.TextContent{Type: "text", Text: "second"},
			}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, TextOf(tc.result))
		})
	}
}
