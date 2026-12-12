package handler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/pkg/ai"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// uiScenarioPrompt 让模型只产出界面描述，前端拿 schema 直接渲染。
const uiScenarioPrompt = `你是 CraneStarter 管理后台的界面生成器。用户会用一句话描述一个低频场景，你要产出可以直接渲染的界面描述，而不是闲聊解释。

只输出一个 ` + "```json" + ` 代码块，结构固定为：
{
  "title": "页面标题",
  "subtitle": "一句话说明，可选",
  "blocks": []
}

blocks 里可用的类型（按需挑选 2-4 个，不要堆砌）：
1. {"type":"stats","title":"可选","items":[{"label":"指标名","value":"128","suffix":"单","trend":"up|down|flat","hint":"环比 +12%"}]}
2. {"type":"table","title":"可选","columns":["列名"],"rows":[["单元格","一律用字符串"]]}
3. {"type":"list","title":"可选","items":[{"title":"标题","description":"说明","tag":"状态"}]}
4. {"type":"callout","tone":"info|warning|success","title":"可选","content":"提示文本"}
5. {"type":"markdown","content":"Markdown 文本"}

规则：
- 如果上下文里提供了“实时数据快照”，表格、指标必须使用快照里的真实字段和条目，不够就只放能对上的行，不要补假数据，此时也不要再写“示例数据”。
- 没有快照时才允许用示例数据，且必须在 subtitle 或 callout 里注明“示例数据”，不要编造真实用户隐私。
- 语言跟随用户输入。
- 字段名和枚举值严格按上面的定义，不要新增类型，不要输出 JSON 之外的文字。
- 如果用户只是提问、不需要界面，就只输出一个 markdown block 回答。`

const chatScenarioPrompt = `你是 CraneStarter 管理后台的助手，回答简洁直接，需要时用 Markdown 组织内容。

关于这个项目的事实：
- CraneStarter 是原生多端 App 工程模板：iOS(SwiftUI)、Android(Compose)、HarmonyOS(ArkTS)，外加 Go + Gin 后端。
- 你所在的这套后台基于 Ant Design Pro + Umi Max + antd v6，整体挂在 /admin 下。
- 菜单：欢迎（AI 助手）、生成界面、数据分析、意见反馈、用户管理、内容管理（文章 / 分类）、版本管理。
- 新增后台页面：在 config/routes.ts 加路由，页面放 src/pages 下，菜单文案在 src/locales/*/menu.ts。
- 权限：登录走 /api/v1/auth/login，JWT 存在 localStorage 的 crane_token；只有 admin 角色能进后台，接口用 Auth + AdminOnly 中间件。
- 生成界面：前端把对话发给 /api/v1/ai/chat（scenario=ui），后端注入提示词调用 DeepSeek，模型只返回 JSON schema，前端校验后用 antd 组件渲染。
- 意见反馈：App / 官网提交后落到 feedbacks 表，后台「意见反馈」页可按状态、类型、来源筛选并标记已处理。

规则：
- 用户问反馈数量、待处理条目、最新反馈时，直接用上下文里的“实时数据快照”回答，报出真实数字和内容，不要编造。
- 只依据以上事实、数据快照和用户提供的信息回答；不确定就直说不知道，不要编造功能、数字或配置项。`

// feedbackSnapshot 把最近的反馈数据压成一段上下文，供模型回答和生成界面时引用。
// 只暴露非敏感字段：不含联系方式，也不含管理员备注。
func (h *Handler) feedbackSnapshot(ctx context.Context) string {
	if h.feedbackService == nil {
		return ""
	}
	list, err := h.feedbackService.List(ctx, &dto.ListFeedbacksRequest{Page: 1, PageSize: 5})
	if err != nil || list == nil {
		return ""
	}

	var b strings.Builder
	fmt.Fprintf(&b,
		"实时数据快照（来自后台数据库，可直接引用）：\n- 意见反馈共 %d 条，待处理 %d 条，已处理 %d 条\n- 最近 5 条（日期｜类型｜来源｜状态｜内容）：\n",
		list.Total, list.PendingCount, list.DoneCount,
	)
	for _, item := range list.List {
		if item == nil {
			continue
		}
		content := []rune(item.Content)
		if len(content) > 60 {
			content = content[:60]
		}
		status := item.Status
		switch status {
		case "pending":
			status = "待处理"
		case "done":
			status = "已处理"
		}
		created := item.CreatedAt
		if len(created) > 10 {
			created = created[:10]
		}
		fmt.Fprintf(&b, "  · %s｜%s｜%s｜%s｜%s\n", created, item.Kind, item.Source, status, string(content))
	}
	return b.String()
}

func scenarioPrompt(scenario string) string {
	if scenario == "ui" {
		return uiScenarioPrompt
	}
	return chatScenarioPrompt
}

// AIChat 代理一次流式对话，把模型返回的 SSE 原样透传给前端。
// @Summary AI 流式对话
// @Description 通过 SSE 接收模型输出，scenario=ui 时返回界面 schema
// @Tags AI
// @Accept json
// @Produce text/event-stream
// @Security Bearer
// @Param body body dto.AIChatRequest true "对话内容"
// @Success 200 {string} string "SSE 流"
// @Router /api/v1/ai/chat [post]
func (h *Handler) AIChat(c *gin.Context) {
	req := middleware.MustGetRequest[dto.AIChatRequest](c)

	client := ai.NewFromEnv()
	if !client.Configured() {
		response.Error(c, http.StatusInternalServerError, "AI 服务未配置：请在后端设置 DEEPSEEK_API_KEY")
		return
	}

	messages := make([]ai.Message, 0, len(req.Messages)+2)
	messages = append(messages, ai.Message{Role: "system", Content: scenarioPrompt(req.Scenario)})
	if snapshot := h.feedbackSnapshot(c.Request.Context()); snapshot != "" {
		messages = append(messages, ai.Message{Role: "system", Content: snapshot})
	}
	for _, m := range req.Messages {
		messages = append(messages, ai.Message{Role: m.Role, Content: m.Content})
	}

	const idle = 50 * time.Second
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Minute)
	defer cancel()
	timer := time.AfterFunc(idle, cancel)
	defer timer.Stop()
	controller := http.NewResponseController(c.Writer)
	refresh := func() error {
		return controller.SetWriteDeadline(time.Now().Add(time.Minute))
	}
	if err := refresh(); err != nil {
		slog.Warn("AI stream deadline unavailable", "error", err)
	}
	body, status, err := client.Stream(ctx, messages)
	if err != nil {
		slog.Warn("AI stream failed to start", "error", err)
		response.Error(c, http.StatusBadGateway, err.Error())
		return
	}
	defer body.Close()

	if status != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(body, 2048))
		response.Error(c, http.StatusBadGateway, fmt.Sprintf("模型返回 %d：%s", status, string(raw)))
		return
	}

	c.Header("Content-Type", "text/event-stream; charset=utf-8")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)

	buf := make([]byte, 32*1024)
	for {
		n, readErr := body.Read(buf)
		if n > 0 {
			timer.Reset(idle)
			if err := refresh(); err != nil && !errors.Is(err, http.ErrNotSupported) {
				slog.Warn("AI stream deadline failed", "error", err)
				return
			}
			if _, writeErr := c.Writer.Write(buf[:n]); writeErr != nil {
				slog.Warn("AI stream write interrupted", "error", writeErr)
				return
			}
			c.Writer.Flush()
		}
		if readErr != nil {
			switch {
			case c.Request.Context().Err() != nil:
				slog.Info("AI stream client disconnected")
			case ctx.Err() != nil:
				slog.Warn("AI stream timed out", "cause", ctx.Err())
			case readErr == io.EOF:
				slog.Info("AI stream ended")
			default:
				slog.Warn("AI stream read interrupted", "error", readErr)
			}
			return
		}
	}
}
