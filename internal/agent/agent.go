package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	openai "github.com/sashabaranov/go-openai"

	"helloagent/internal/skills"
)

const (
	deepSeekBaseURL = "https://api.deepseek.com"
	deepSeekModel   = "deepseek-v4-flash"
)

// DeepSeekAgent AI Agent，支持 Function Calling + 技能系统
type DeepSeekAgent struct {
	Name     string
	client   *openai.Client
	messages []openai.ChatCompletionMessage
	sm       *skills.Manager
}

// New 创建新的 Agent
func New(name string, sm *skills.Manager) *DeepSeekAgent {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		fmt.Println("⚠️  未设置 DEEPSEEK_API_KEY 环境变量，将使用模拟模式")
		return &DeepSeekAgent{Name: name, sm: sm}
	}

	config := openai.DefaultConfig(apiKey)
	config.BaseURL = deepSeekBaseURL
	client := openai.NewClientWithConfig(config)

	return &DeepSeekAgent{
		Name:    name,
		client:  client,
		sm:      sm,
		messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: fmt.Sprintf("你是一个名为 %s 的 AI Agent，拥有多种技能可以帮助用户。请用中文回答。", name),
			},
		},
	}
}

// Chat 发送消息，支持自动调用技能工具
func (a *DeepSeekAgent) Chat(ctx context.Context, userInput string) (string, error) {
	if a.client == nil {
		return fmt.Sprintf("[模拟回复] 你好！我是 %s。你说了: %s", a.Name, userInput), nil
	}

	a.messages = append(a.messages, openai.ChatCompletionMessage{
		Role: openai.ChatMessageRoleUser, Content: userInput,
	})

	tools := a.sm.AllTools()
	toolMap := make(map[string]*skills.MCPTool, len(tools))
	for _, t := range tools {
		toolMap[t.Name] = t
	}

	for {
		openaiTools := make([]openai.Tool, 0, len(tools))
		for _, t := range tools {
			openaiTools = append(openaiTools, t.GetOpenAITool())
		}

		resp, err := a.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
			Model:    deepSeekModel,
			Messages: a.messages,
			Tools:    openaiTools,
		})
		if err != nil {
			return "", fmt.Errorf("AI 调用失败: %w", err)
		}

		msg := resp.Choices[0].Message
		a.messages = append(a.messages, msg)

		if len(msg.ToolCalls) == 0 {
			return msg.Content, nil
		}

		for _, tc := range msg.ToolCalls {
			handler, ok := toolMap[tc.Function.Name]
			if !ok {
				a.messages = append(a.messages, openai.ChatCompletionMessage{
					Role: openai.ChatMessageRoleTool, ToolCallID: tc.ID,
					Content: fmt.Sprintf("错误: 未知工具 %s", tc.Function.Name),
				})
				continue
			}

			var args map[string]any
			if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
				a.messages = append(a.messages, openai.ChatCompletionMessage{
					Role: openai.ChatMessageRoleTool, ToolCallID: tc.ID,
					Content: fmt.Sprintf("参数解析失败: %v", err),
				})
				continue
			}

			result, err := handler.Handler(args)
			if err != nil {
				result = fmt.Sprintf("工具执行失败: %v", err)
			}
			a.messages = append(a.messages, openai.ChatCompletionMessage{
				Role: openai.ChatMessageRoleTool, ToolCallID: tc.ID, Content: result,
			})
		}
	}
}

// Greet 打印欢迎信息
func (a *DeepSeekAgent) Greet() {
	fmt.Printf("🤖 Hello! I am %s (DeepSeek V4 Flash + Skills)\n", a.Name)
	infos := a.sm.List()
	fmt.Printf("   已加载 %d 个技能, %d 个工具\n", len(infos), len(a.sm.AllTools()))
	for _, si := range infos {
		fmt.Printf("   📦 %s - %s (%d 个工具)\n", si.Name, si.Description, si.ToolCount)
	}
	fmt.Println("  输入 'exit' 或 'quit' 退出对话")
}
