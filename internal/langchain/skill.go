package langchain

import (
	"fmt"

	"helloagent/internal/skills"
)

// NewLangChainSkill 创建 LangChain 技能
// 将链（Chain）封装为 MCP 工具，供 AI 调用
func NewLangChainSkill() *skills.Skill {
	// 初始化三条链
	chains := []Chain{
		NewTranslateChain(),
		NewSummarizeChain(),
		NewQnAChain(),
	}

	tools := make([]*skills.MCPTool, 0, len(chains))
	for _, c := range chains {
		chain := c // capture
		tools = append(tools, &skills.MCPTool{
			Name:        chain.Name(),
			Description: chain.Description(),
			Parameters:  chainParams(chain),
			Handler: func(args map[string]any) (string, error) {
				input := buildInput(args)
				output, err := chain.Run(input)
				if err != nil {
					return "", err
				}
				return fmt.Sprintf("%s\n\n生成的提示词:\n%s", output.Result, output.Prompt), nil
			},
		})
	}

	return &skills.Skill{
		Name:        "LangChain 技能",
		Description: "基于 LangChain 模式的提示模板链，支持翻译、摘要、知识问答",
		Tools:       tools,
	}
}

// chainParams 根据链类型生成参数定义
func chainParams(c Chain) map[string]any {
	base := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"text": map[string]any{
				"type":        "string",
				"description": "要处理的文本内容",
			},
		},
		"required": []string{"text"},
	}

	props := base["properties"].(map[string]any)

	switch c.Name() {
	case "translate_chain":
		props["language"] = map[string]any{
			"type":        "string",
			"description": "目标语言（如: 英语、日语、法语），默认英语",
		}
	case "summarize_chain":
		props["style"] = map[string]any{
			"type":        "string",
			"description": "摘要风格（如: 简洁、详细、学术），默认简洁",
		}
	case "qna_chain":
		props["question"] = map[string]any{
			"type":        "string",
			"description": "要提出的问题",
		}
	}

	return base
}

// buildInput 从工具参数构建 ChainInput
func buildInput(args map[string]any) ChainInput {
	input := ChainInput{
		Vars: make(map[string]string),
	}
	if text, ok := args["text"].(string); ok {
		input.Text = text
	}
	for k, v := range args {
		if k == "text" {
			continue
		}
		if s, ok := v.(string); ok {
			input.Vars[k] = s
		}
	}
	return input
}
