package mcpserver

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"helloagent/internal/skills"
)

// Run 启动 MCP 服务器（HTTP Streamable 模式）
func Run(port int, sm *skills.Manager) {
	//
	// 7U6EGG4W2WBBACVRRA4DFGR53I
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "helloagent",
		Version: "v1.0.0",
	}, nil)

	// 注册所有技能工具
	for _, t := range sm.AllTools() {
		registerTool(server, t)
	}

	// 构建首页 HTML
	infoHTML := buildInfoHTML(port, sm)

	handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		return server
	}, nil)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, infoHTML)
	})
	mux.Handle("/mcp", handler)

	startupLog(port, sm)
	addr := fmt.Sprintf(":%d", port)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("MCP 服务器运行失败: %v", err)
	}
}

// registerTool 注册工具到 MCP 服务器
func registerTool(server *mcp.Server, t *skills.MCPTool) {
	props, _ := t.Parameters["properties"].(map[string]any)
	required, _ := t.Parameters["required"].([]string)

	mcp.AddTool(server, &mcp.Tool{
		Name:        t.Name,
		Description: t.Description,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": props,
			"required":   required,
		},
	}, func(ctx context.Context, req *mcp.CallToolRequest, input map[string]any) (*mcp.CallToolResult, any, error) {
		output, err := t.Handler(input)
		if err != nil {
			result := &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("错误: %v", err)}},
			}
			result.SetError(err)
			return result, nil, nil
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: output}},
		}, nil, nil
	})
}

// buildInfoHTML 生成首页 HTML
func buildInfoHTML(port int, sm *skills.Manager) string {
	var skillItems, toolItems string
	for _, si := range sm.List() {
		skillItems += fmt.Sprintf("<li><strong>%s</strong> — %s (%d 个工具)</li>\n", si.Name, si.Description, si.ToolCount)
	}
	for _, t := range sm.AllTools() {
		toolItems += fmt.Sprintf("<li><code>%s</code> — %s</li>\n", t.Name, t.Description)
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="utf-8"><title>helloagent MCP Server</title>
<style>body{font-family:sans-serif;max-width:700px;margin:40px auto;padding:0 20px;line-height:1.7}
pre{background:#f5f5f5;padding:12px;border-radius:6px;overflow-x:auto}
code{background:#f0f0f0;padding:2px 6px;border-radius:3px}
h1{border-bottom:2px solid #eee;padding-bottom:8px}</style></head>
<body>
<h1>🤖 helloagent MCP Server</h1>
<p>MCP 端点: <code>http://localhost:%[1]d/mcp</code></p>
<h2>技能列表</h2><ul>%s</ul>
<h2>工具列表</h2><ul>%s</ul>
<h2>MCP 配置示例</h2>
<pre>{
  "mcpServers": {
    "helloagent": {
      "url": "http://localhost:%[1]d/mcp"
    }
  }
}</pre>
</body></html>`, port, skillItems, toolItems)
}

// startupLog 打印启动信息
func startupLog(port int, sm *skills.Manager) {
	fmt.Fprintf(os.Stderr, "🤖 helloagent MCP Server\n")
	fmt.Fprintf(os.Stderr, "   地址: http://localhost:%d/\n", port)
	fmt.Fprintf(os.Stderr, "   技能: %d 个技能, %d 个工具\n", len(sm.List()), len(sm.AllTools()))
	for _, si := range sm.List() {
		fmt.Fprintf(os.Stderr, "     📦 %s\n", si.Name)
	}
	fmt.Fprintf(os.Stderr, "   按 Ctrl+C 停止\n\n")
}
