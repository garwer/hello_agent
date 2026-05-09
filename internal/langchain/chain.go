package langchain

import "fmt"

// ---------------------------------------------------------------------------
// Chain 接口 — LangChain 核心抽象：一个可执行的链
// ---------------------------------------------------------------------------

// ChainInput 链的输入
type ChainInput struct {
	Text string            // 主要文本
	Vars map[string]string // 补充变量
}

// ChainOutput 链的输出
type ChainOutput struct {
	Prompt string // 生成的提示词
	Result string // 处理结果
}

// Chain 定义一个可执行的链
type Chain interface {
	Name() string
	Description() string
	Run(input ChainInput) (*ChainOutput, error)
}

// ---------------------------------------------------------------------------
// TranslateChain — 翻译链
// ---------------------------------------------------------------------------

// TranslateChain 翻译链：将文本翻译成目标语言
type TranslateChain struct {
	template *PromptTemplate
}

// NewTranslateChain 创建翻译链
func NewTranslateChain() *TranslateChain {
	return &TranslateChain{
		template: NewPromptTemplate("translate",
			`请将以下内容翻译成{{.language}}，直接输出翻译结果，不要添加解释：

{{.text}}`),
	}
}

func (c *TranslateChain) Name() string        { return "translate_chain" }
func (c *TranslateChain) Description() string { return "将文本翻译成指定语言" }

func (c *TranslateChain) Run(input ChainInput) (*ChainOutput, error) {
	vars := input.Vars
	if vars == nil {
		vars = make(map[string]string)
	}
	vars["text"] = input.Text

	lang := vars["language"]
	if lang == "" {
		lang = "英语"
	}
	vars["language"] = lang

	prompt, err := c.template.Format(vars)
	if err != nil {
		return nil, fmt.Errorf("翻译链模板渲染失败: %w", err)
	}
	return &ChainOutput{Prompt: prompt, Result: fmt.Sprintf("[翻译链] 已生成翻译提示词（目标语言: %s）", lang)}, nil
}

// ---------------------------------------------------------------------------
// SummarizeChain — 摘要链
// ---------------------------------------------------------------------------

// SummarizeChain 摘要链：提炼文本摘要
type SummarizeChain struct {
	template *PromptTemplate
}

// NewSummarizeChain 创建摘要链
func NewSummarizeChain() *SummarizeChain {
	return &SummarizeChain{
		template: NewPromptTemplate("summarize",
			`请对以下内容进行{{.style}}摘要，要求简洁清晰，保留关键信息：

{{.text}}`),
	}
}

func (c *SummarizeChain) Name() string        { return "summarize_chain" }
func (c *SummarizeChain) Description() string { return "对文本进行摘要提炼" }

func (c *SummarizeChain) Run(input ChainInput) (*ChainOutput, error) {
	vars := input.Vars
	if vars == nil {
		vars = make(map[string]string)
	}
	vars["text"] = input.Text

	style := vars["style"]
	if style == "" {
		style = "简洁"
	}
	vars["style"] = style

	prompt, err := c.template.Format(vars)
	if err != nil {
		return nil, fmt.Errorf("摘要链模板渲染失败: %w", err)
	}
	return &ChainOutput{Prompt: prompt, Result: fmt.Sprintf("[摘要链] 已生成摘要提示词（风格: %s）", style)}, nil
}

// ---------------------------------------------------------------------------
// QnAChain — 知识问答链
// ---------------------------------------------------------------------------

// QnAChain 知识问答链：基于上下文回答问题
type QnAChain struct {
	template *PromptTemplate
}

// NewQnAChain 创建知识问答链
func NewQnAChain() *QnAChain {
	return &QnAChain{
		template: NewPromptTemplate("qna",
			`请基于以下信息回答问题。如果信息不足以回答，请如实告知。

## 背景信息
{{.context}}

## 问题
{{.question}}

请用中文回答：`),
	}
}

func (c *QnAChain) Name() string        { return "qna_chain" }
func (c *QnAChain) Description() string { return "基于上下文信息回答问题" }

func (c *QnAChain) Run(input ChainInput) (*ChainOutput, error) {
	vars := input.Vars
	if vars == nil {
		vars = make(map[string]string)
	}
	vars["context"] = input.Text

	question := vars["question"]
	if question == "" {
		question = "请总结以上信息"
	}
	vars["question"] = question

	prompt, err := c.template.Format(vars)
	if err != nil {
		return nil, fmt.Errorf("问答链模板渲染失败: %w", err)
	}
	return &ChainOutput{Prompt: prompt, Result: fmt.Sprintf("[问答链] 已生成问答提示词")}, nil
}
