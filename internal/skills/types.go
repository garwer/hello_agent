package skills

// ---------------------------------------------------------------------------
// 工具 & 技能类型定义
// ---------------------------------------------------------------------------

import openai "github.com/sashabaranov/go-openai"

// ToolHandler 工具处理函数
type ToolHandler func(args map[string]any) (string, error)

// MCPTool 描述一个工具
type MCPTool struct {
	Name        string
	Description string
	Parameters  map[string]any
	Handler     ToolHandler
}

// GetOpenAITool 转为 OpenAI Tool 格式
func (t *MCPTool) GetOpenAITool() openai.Tool {
	return openai.Tool{
		Type: openai.ToolTypeFunction,
		Function: &openai.FunctionDefinition{
			Name:        t.Name,
			Description: t.Description,
			Parameters:  t.Parameters,
		},
	}
}

// Skill 定义一个技能
type Skill struct {
	Name        string
	Description string
	Tools       []*MCPTool
	start       func() error
	stop        func()
}

// SkillInfo 技能展示信息
type SkillInfo struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	ToolCount   int      `json:"tool_count"`
	ToolNames   []string `json:"tool_names"`
}

// ExternalSkillConfig 外部技能配置（JSON）
type ExternalSkillConfig struct {
	Name    string   `json:"name"`
	Desc    string   `json:"desc"`
	Type    string   `json:"type"` // "subprocess" 或 "http"
	Command string   `json:"command"`
	Args    []string `json:"args"`
	URL     string   `json:"url"`
}

// SkillsConfig 技能配置文件结构
type SkillsConfig struct {
	Skills []ExternalSkillConfig `json:"skills"`
}
