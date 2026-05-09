package skills

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ---------------------------------------------------------------------------
// SkillManager 技能管理器
// ---------------------------------------------------------------------------

// Manager 管理所有技能
type Manager struct {
	skills  []*Skill
	toolMap map[string]*MCPTool
	list    []*MCPTool
}

// NewManager 创建技能管理器，自动加载内置技能
func NewManager() *Manager {
	sm := &Manager{
		toolMap: make(map[string]*MCPTool),
	}
	sm.Add(NewTimeSkill())
	sm.Add(NewCalculatorSkill())
	sm.Add(NewEchoSkill())
	return sm
}

// Add 添加一个技能
func (sm *Manager) Add(skill *Skill) {
	sm.skills = append(sm.skills, skill)
	for _, t := range skill.Tools {
		if _, dup := sm.toolMap[t.Name]; !dup {
			sm.toolMap[t.Name] = t
			sm.list = append(sm.list, t)
		}
	}
}

// AllTools 返回所有工具
func (sm *Manager) AllTools() []*MCPTool { return sm.list }

// FindTool 根据名称查找工具
func (sm *Manager) FindTool(name string) *MCPTool { return sm.toolMap[name] }

// List 返回所有技能信息
func (sm *Manager) List() []SkillInfo {
	var infos []SkillInfo
	for _, s := range sm.skills {
		names := make([]string, len(s.Tools))
		for i, t := range s.Tools {
			names[i] = t.Name
		}
		infos = append(infos, SkillInfo{
			Name:        s.Name,
			Description: s.Description,
			ToolCount:   len(s.Tools),
			ToolNames:   names,
		})
	}
	return infos
}

// ---------------------------------------------------------------------------
// 外部技能加载
// ---------------------------------------------------------------------------

// LoadConfig 从 JSON 文件加载外部技能配置
func LoadConfig(path string) (*SkillsConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取技能配置失败: %w", err)
	}
	var cfg SkillsConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析技能配置失败: %w", err)
	}
	return &cfg, nil
}

// LoadExternal 从配置加载外部技能到管理器
func (sm *Manager) LoadExternal(cfg *SkillsConfig) {
	for _, sc := range cfg.Skills {
		skill, err := connect(&sc)
		if err != nil {
			fmt.Fprintf(os.Stderr, "⚠️  加载外部技能 %s 失败: %v\n", sc.Name, err)
			continue
		}
		sm.Add(skill)
		fmt.Fprintf(os.Stderr, "✅ 加载外部技能: %s (%d 个工具)\n", skill.Name, len(skill.Tools))
	}
}

// connect 连接到外部 MCP 服务器并发现工具
func connect(cfg *ExternalSkillConfig) (*Skill, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var session *mcp.ClientSession
	var err error

	switch cfg.Type {
	case "subprocess":
		cmd := exec.CommandContext(ctx, cfg.Command, cfg.Args...)
		transport := &mcp.CommandTransport{Command: cmd}
		client := mcp.NewClient(&mcp.Implementation{Name: "helloagent", Version: "v1.0.0"}, nil)
		session, err = client.Connect(ctx, transport, nil)

	case "http":
		transport := &mcp.StreamableClientTransport{
			HTTPClient: http.DefaultClient,
			Endpoint:   cfg.URL,
		}
		client := mcp.NewClient(&mcp.Implementation{Name: "helloagent", Version: "v1.0.0"}, nil)
		session, err = client.Connect(ctx, transport, nil)

	default:
		return nil, fmt.Errorf("不支持的技能类型: %s", cfg.Type)
	}
	if err != nil {
		return nil, fmt.Errorf("连接失败: %w", err)
	}

	toolsResult, err := session.ListTools(ctx, nil)
	if err != nil {
		session.Close()
		return nil, fmt.Errorf("发现工具失败: %w", err)
	}

	var tools []*MCPTool
	for _, t := range toolsResult.Tools {
		tt := t // capture
		tools = append(tools, &MCPTool{
			Name:        tt.Name,
			Description: tt.Description,
			Parameters:  toParams(tt.InputSchema),
			Handler: func(args map[string]any) (string, error) {
				callCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				res, err := session.CallTool(callCtx, &mcp.CallToolParams{
					Name:      tt.Name,
					Arguments: args,
				})
				if err != nil {
					return "", fmt.Errorf("调用工具 %s 失败: %w", tt.Name, err)
				}
				if len(res.Content) == 0 {
					return "(无返回)", nil
				}
				if text, ok := res.Content[0].(*mcp.TextContent); ok {
					return text.Text, nil
				}
				return "(非文本返回)", nil
			},
		})
	}

	name := cfg.Name
	if name == "" {
		name = cfg.Command
	}

	return &Skill{
		Name:        name,
		Description: cfg.Desc,
		Tools:       tools,
		start:       func() error { return nil },
		stop:        func() { session.Close() },
	}, nil
}

// toParams 将 MCP Tool InputSchema 转为参数定义
func toParams(schema any) map[string]any {
	m, ok := schema.(map[string]any)
	if !ok {
		return map[string]any{"type": "object", "properties": map[string]any{}}
	}
	if _, hasType := m["type"]; !hasType {
		m["type"] = "object"
	}
	if _, hasProps := m["properties"]; !hasProps {
		m["properties"] = map[string]any{}
	}
	return m
}
