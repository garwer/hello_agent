package skills

import "time"

// NewTimeSkill 创建时间技能
func NewTimeSkill() *Skill {
	return &Skill{
		Name:        "时间技能",
		Description: "获取当前日期和时间",
		Tools: []*MCPTool{
			{
				Name:        "get_current_time",
				Description: "获取当前日期和时间",
				Parameters: map[string]any{
					"type":       "object",
					"properties": map[string]any{},
				},
				Handler: func(args map[string]any) (string, error) {
					return "当前时间: " + time.Now().Format("2006-01-02 15:04:05"), nil
				},
			},
		},
	}
}

// NewCalculatorSkill 创建计算器技能
func NewCalculatorSkill() *Skill {
	return &Skill{
		Name:        "计算器技能",
		Description: "计算数学表达式",
		Tools: []*MCPTool{
			{
				Name:        "calculator",
				Description: "计算数学表达式",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"expression": map[string]any{
							"type":        "string",
							"description": "数学表达式, 如 1+2*3",
						},
					},
					"required": []string{"expression"},
				},
				Handler: func(args map[string]any) (string, error) {
					expr, _ := args["expression"].(string)
					return "计算结果: " + expr + " = ? (演示工具调用成功)", nil
				},
			},
		},
	}
}

// NewEchoSkill 创建回显技能
func NewEchoSkill() *Skill {
	return &Skill{
		Name:        "回显技能",
		Description: "回显用户输入的消息",
		Tools: []*MCPTool{
			{
				Name:        "echo",
				Description: "回显用户输入的消息",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"message": map[string]any{
							"type":        "string",
							"description": "要回显的消息",
						},
					},
					"required": []string{"message"},
				},
				Handler: func(args map[string]any) (string, error) {
					msg, _ := args["message"].(string)
					return "Echo: " + msg, nil
				},
			},
		},
	}
}
