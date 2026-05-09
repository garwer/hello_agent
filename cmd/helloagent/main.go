package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"helloagent/internal/agent"
	"helloagent/internal/langchain"
	"helloagent/internal/mcpserver"
	"helloagent/internal/skills"
)

func main() {
	var mode string
	var port int
	var skillsCfg string
	flag.StringVar(&mode, "mode", "chat", "运行模式: chat (交互对话) 或 mcp-server (MCP 服务器)")
	flag.IntVar(&port, "port", 8080, "MCP 服务器端口 (仅 mcp-server 模式)")
	flag.StringVar(&skillsCfg, "skills-config", "", "外部技能配置文件路径 (JSON)")
	flag.Parse()

	// 初始化技能管理器
	sm := skills.NewManager()
	// 注册 LangChain 技能（翻译、摘要、问答链）
	sm.Add(langchain.NewLangChainSkill())
	if skillsCfg != "" {
		cfg, err := skills.LoadConfig(skillsCfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "⚠️  加载技能配置失败: %v\n", err)
		} else {
			sm.LoadExternal(cfg)
		}
	}

	switch mode {
	case "mcp-server":
		mcpserver.Run(port, sm)
	case "chat":
		fallthrough
	default:
		runChat(sm)
	}
}

func runChat(sm *skills.Manager) {
	ag := agent.New("helloagent", sm)
	ag.Greet()

	scanner := bufio.NewScanner(os.Stdin)
	ctx := context.Background()

	for {
		fmt.Print("💬 请输入: ")
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		lower := strings.ToLower(input)
		switch {
		case lower == "exit" || lower == "quit":
			fmt.Println("👋 再见！")
			return

		case strings.HasPrefix(lower, "/skills"):
			for _, si := range sm.List() {
				fmt.Printf("  📦 %s - %s\n   工具: %s\n", si.Name, si.Description, strings.Join(si.ToolNames, ", "))
			}
			fmt.Println()
			continue

		case strings.HasPrefix(lower, "/tools"):
			for _, t := range sm.AllTools() {
				fmt.Printf("  📎 %s - %s\n", t.Name, t.Description)
			}
			fmt.Println()
			continue
		}

		chatCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
		reply, err := ag.Chat(chatCtx, input)
		cancel()

		if err != nil {
			fmt.Fprintf(os.Stderr, "❌ 错误: %v\n", err)
			continue
		}
		fmt.Printf("🤖 %s: %s\n\n", ag.Name, reply)
	}
}
