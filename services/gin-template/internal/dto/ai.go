package dto

// AIChatMessage 对话中的一条消息
type AIChatMessage struct {
	Role    string `json:"role" binding:"required,oneof=system user assistant"`
	Content string `json:"content" binding:"required,max=8000"`
}

// AIChatRequest 一次流式对话请求
type AIChatRequest struct {
	Messages []AIChatMessage `json:"messages" binding:"required,min=1,max=30,dive"`
	// Scenario 决定后端注入哪套系统提示词：ui = 生成界面 schema，chat = 普通问答
	Scenario string `json:"scenario" binding:"omitempty,oneof=ui chat"`
}
