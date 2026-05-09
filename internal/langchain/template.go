package langchain

import (
	"bytes"
	"fmt"
	"text/template"
)

// PromptTemplate LangChain 提示模板
// 使用 Go text/template 语法进行变量替换
type PromptTemplate struct {
	Name     string
	Template string
}

// NewPromptTemplate 创建提示模板
// templateStr 支持 {{.变量名}} 语法
func NewPromptTemplate(name, templateStr string) *PromptTemplate {
	return &PromptTemplate{Name: name, Template: templateStr}
}

// Format 用变量填充模板，返回渲染后的字符串
func (pt *PromptTemplate) Format(vars map[string]string) (string, error) {
	tmpl, err := template.New(pt.Name).Parse(pt.Template)
	if err != nil {
		return "", fmt.Errorf("模板解析失败: %w", err)
	}

	// map[string]string → map[string]any 兼容 text/template
	anyVars := make(map[string]any, len(vars))
	for k, v := range vars {
		anyVars[k] = v
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, anyVars); err != nil {
		return "", fmt.Errorf("模板渲染失败: %w", err)
	}
	return buf.String(), nil
}
