# helloagent

一个基于 DeepSeek V4 Flash + MCP 协议的 AI Agent 项目。

## 快速开始

### Chat 模式（交互式对话 + 工具调用）

```bash
set DEEPSEEK_API_KEY=sk-your-key-here
go run .
# 默认进入 chat 模式，输入 /tools 查看工具列表
```

### MCP Server 模式（通过 HTTP 暴露工具）

```bash
go run . -mode mcp-server
# 默认监听 http://localhost:8080/mcp
```

MCP 客户端（如 VS Code、Cursor）可通过 HTTP 协议连接，使用 `get_current_time`、`calculator`、`echo` 等工具。

```bash
# 指定端口
go run . -mode mcp-server -port 9090
```

## 项目结构

```
helloagent/
├── main.go       # 入口文件（双模式: chat / mcp-server）
├── agent.go      # DeepSeek Agent + Function Calling 支持
├── tools.go      # 工具定义和实现（时间、计算器、回声）
├── mcpserver.go  # MCP 服务器（HTTP Streamable Transport）
├── go.mod
├── go.sum
└── README.md
```

## MCP 协议能力

项目通过官方 [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk) 实现了 MCP 服务器：

- **HTTP 传输**：通过 `StreamableHTTPHandler` 在 HTTP 端口上提供 MCP 服务
- **双向兼容**：既可作为独立 MCP Server 运行，也可在 Chat 模式下通过 DeepSeek Function Calling 自动调用工具
- **内置工具**：
  - `get_current_time` — 获取当前日期时间
  - `calculator` — 计算数学表达式（演示）
  - `echo` — 回显消息
- **模拟模式**：未设置 API Key 时自动降级，保证可运行