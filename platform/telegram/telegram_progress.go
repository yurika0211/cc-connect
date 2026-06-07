package telegram

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"

	"github.com/chenhg5/cc-connect/core"

	"github.com/go-telegram/bot/models"
)

const (
	// Telegram allows 4096 message characters. Keep a small margin because
	// parse-mode wrappers and entities are counted inconsistently across errors.
	telegramProgressMaxRunes        = 3900
	telegramProgressToolNameMaxRune = 120
)

type renderedTelegramContent struct {
	text      string
	parseMode models.ParseMode
	fallback  string
}

type telegramProgressToolStep struct {
	Name    string
	Display string
	Done    bool
	Failed  bool
}

func renderTelegramContent(content string) renderedTelegramContent {
	if payload, ok := core.ParseProgressCardPayload(content); ok {
		htmlText := renderTelegramProgressPayloadHTML(payload)
		plainText := renderTelegramProgressPayloadText(payload)
		if htmlText == "" {
			htmlText = core.MarkdownToSimpleHTML(plainText)
		}
		if plainText == "" {
			plainText = telegramProgressFallbackText(payload)
		}
		return renderedTelegramContent{
			text:      htmlText,
			parseMode: models.ParseModeHTML,
			fallback:  plainText,
		}
	}

	return renderedTelegramContent{
		text:      core.MarkdownToSimpleHTML(content),
		parseMode: models.ParseModeHTML,
		fallback:  content,
	}
}

func renderTelegramProgressPayloadHTML(payload *core.ProgressCardPayload) string {
	if payload == nil {
		return ""
	}
	lang := progressPayloadLang(payload)
	reasoning := collectTelegramReasoningTrace(payload.Items)
	tools := collectTelegramToolTrace(payload.Items)
	agents := collectTelegramAgentTrace(payload.Items)

	htmlText := buildTelegramProgressPayloadHTML(lang, reasoning, tools, agents, payload.State, len(tools), len(agents))
	if telegramProgressFits(htmlText) {
		return htmlText
	}
	return fitTelegramProgressPayloadHTML(lang, reasoning, tools, agents, payload.State)
}

func buildTelegramProgressPayloadHTML(lang core.Language, reasoning []string, tools []string, agents []string, state core.ProgressCardState, toolCount int, agentCount int) string {
	var sections []string
	if len(reasoning) > 0 {
		sections = append(sections,
			"<b>"+html.EscapeString(progressTraceReasoningTitle(lang))+"</b>\n"+
				"<blockquote expandable>"+html.EscapeString(strings.Join(reasoning, "\n"))+"</blockquote>",
		)
	}
	if len(tools) > 0 {
		body := formatTelegramToolChain(tools)
		if toolCount <= 0 {
			toolCount = len(tools)
		}
		footer := telegramProgressFooter(lang, state, toolCount)
		if footer != "" {
			body += "\n" + footer
		}
		sections = append(sections,
			"<b>"+html.EscapeString(progressTraceToolTitle(lang))+"</b>\n"+
				"<blockquote expandable>"+html.EscapeString(body)+"</blockquote>",
		)
	}
	if len(agents) > 0 {
		body := formatTelegramToolChain(agents)
		if agentCount <= 0 {
			agentCount = len(agents)
		}
		footer := telegramProgressAgentFooter(lang, state, agentCount)
		if footer != "" {
			body += "\n" + footer
		}
		sections = append(sections,
			"<b>"+html.EscapeString(progressTraceAgentTitle(lang))+"</b>\n"+
				"<blockquote expandable>"+html.EscapeString(body)+"</blockquote>",
		)
	}
	return strings.Join(sections, "\n\n")
}

func fitTelegramProgressPayloadHTML(lang core.Language, reasoning []string, tools []string, agents []string, state core.ProgressCardState) string {
	toolCount := len(tools)
	agentCount := len(agents)
	var reservedReasoning []string
	if len(reasoning) > 0 {
		reservedReasoning = []string{progressReasoningLimitNotice(lang)}
	}
	tools = fitTelegramToolTraceForLimit(lang, tools, agents, state, toolCount, agentCount, reservedReasoning)
	text := buildTelegramProgressPayloadHTML(lang, reasoning, tools, agents, state, toolCount, agentCount)
	if telegramProgressFits(text) {
		return text
	}
	agents = fitTelegramAgentTraceForLimit(lang, tools, agents, state, toolCount, agentCount, reservedReasoning)
	text = buildTelegramProgressPayloadHTML(lang, reasoning, tools, agents, state, toolCount, agentCount)
	if telegramProgressFits(text) {
		return text
	}
	reasoning = fitTelegramReasoningTraceForLimit(lang, reasoning, tools, agents, state, toolCount, agentCount)
	text = buildTelegramProgressPayloadHTML(lang, reasoning, tools, agents, state, toolCount, agentCount)
	if telegramProgressFits(text) {
		return text
	}
	tools = fitTelegramToolTraceForLimit(lang, tools, agents, state, toolCount, agentCount, reservedReasoning)
	agents = fitTelegramAgentTraceForLimit(lang, tools, agents, state, toolCount, agentCount, reservedReasoning)
	return buildTelegramProgressPayloadHTML(lang, reservedReasoning, tools, agents, state, toolCount, agentCount)
}

func fitTelegramToolTraceForLimit(lang core.Language, tools []string, agents []string, state core.ProgressCardState, toolCount int, agentCount int, reservedReasoning []string) []string {
	if len(tools) == 0 || telegramProgressFits(buildTelegramProgressPayloadHTML(lang, reservedReasoning, tools, agents, state, toolCount, agentCount)) {
		return tools
	}
	notice := progressToolLimitNotice(lang)
	lo, hi := 0, len(tools)
	best := []string{notice}
	for lo <= hi {
		mid := (lo + hi) / 2
		candidate := []string{notice}
		if mid > 0 {
			candidate = append(candidate, tools[len(tools)-mid:]...)
		}
		if telegramProgressFits(buildTelegramProgressPayloadHTML(lang, reservedReasoning, candidate, agents, state, toolCount, agentCount)) {
			best = candidate
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return best
}

func fitTelegramAgentTraceForLimit(lang core.Language, tools []string, agents []string, state core.ProgressCardState, toolCount int, agentCount int, reservedReasoning []string) []string {
	if len(agents) == 0 || telegramProgressFits(buildTelegramProgressPayloadHTML(lang, reservedReasoning, tools, agents, state, toolCount, agentCount)) {
		return agents
	}
	notice := progressAgentLimitNotice(lang)
	lo, hi := 0, len(agents)
	best := []string{notice}
	for lo <= hi {
		mid := (lo + hi) / 2
		candidate := []string{notice}
		if mid > 0 {
			candidate = append(candidate, agents[len(agents)-mid:]...)
		}
		if telegramProgressFits(buildTelegramProgressPayloadHTML(lang, reservedReasoning, tools, candidate, state, toolCount, agentCount)) {
			best = candidate
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return best
}

func fitTelegramReasoningTraceForLimit(lang core.Language, reasoning []string, tools []string, agents []string, state core.ProgressCardState, toolCount int, agentCount int) []string {
	if len(reasoning) == 0 {
		return reasoning
	}
	body := strings.Join(reasoning, "\n")
	runes := []rune(body)
	notice := progressReasoningLimitNotice(lang)
	lo, hi := 0, len(runes)
	best := []string{notice}
	for lo <= hi {
		mid := (lo + hi) / 2
		candidate := []string{notice}
		if mid > 0 {
			tail := strings.TrimLeft(string(runes[len(runes)-mid:]), "\n")
			if tail != "" {
				candidate = append(candidate, tail)
			}
		}
		if telegramProgressFits(buildTelegramProgressPayloadHTML(lang, candidate, tools, agents, state, toolCount, agentCount)) {
			best = candidate
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return best
}

func telegramProgressFits(text string) bool {
	return len([]rune(text)) <= telegramProgressMaxRunes
}

func renderTelegramProgressPayloadText(payload *core.ProgressCardPayload) string {
	if payload == nil {
		return ""
	}
	lang := progressPayloadLang(payload)
	reasoning := collectTelegramReasoningTrace(payload.Items)
	tools := collectTelegramToolTrace(payload.Items)
	agents := collectTelegramAgentTrace(payload.Items)

	var sections []string
	if len(reasoning) > 0 {
		sections = append(sections, progressTraceReasoningTitle(lang)+"\n"+strings.Join(reasoning, "\n"))
	}
	if len(tools) > 0 {
		body := formatTelegramToolChain(tools)
		footer := telegramProgressFooter(lang, payload.State, len(tools))
		if footer != "" {
			body += "\n" + footer
		}
		sections = append(sections, progressTraceToolTitle(lang)+"\n"+body)
	}
	if len(agents) > 0 {
		body := formatTelegramToolChain(agents)
		footer := telegramProgressAgentFooter(lang, payload.State, len(agents))
		if footer != "" {
			body += "\n" + footer
		}
		sections = append(sections, progressTraceAgentTitle(lang)+"\n"+body)
	}
	return strings.Join(sections, "\n\n")
}

func telegramProgressFallbackText(payload *core.ProgressCardPayload) string {
	if payload == nil {
		return ""
	}
	if text := strings.TrimSpace(strings.Join(payload.Entries, "\n")); text != "" {
		return text
	}
	return "Progress update"
}

func progressPayloadLang(payload *core.ProgressCardPayload) core.Language {
	if payload == nil || strings.TrimSpace(payload.Lang) == "" {
		return core.LangEnglish
	}
	switch core.Language(payload.Lang) {
	case core.LangChinese, core.LangTraditionalChinese, core.LangJapanese, core.LangSpanish:
		return core.Language(payload.Lang)
	default:
		return core.LangEnglish
	}
}

func collectTelegramReasoningTrace(items []core.ProgressCardEntry) []string {
	lines := make([]string, 0, len(items))
	for _, item := range items {
		switch item.Kind {
		case core.ProgressEntryThinking, core.ProgressEntryInfo:
			text := normalizeTelegramTraceText(item.Text)
			if text == "" {
				continue
			}
			if len(lines) > 0 && lines[len(lines)-1] == text {
				continue
			}
			lines = append(lines, text)
		}
	}
	return lines
}

func collectTelegramToolTrace(items []core.ProgressCardEntry) []string {
	steps := buildTelegramToolSteps(items, func(name string) bool {
		return !isTelegramAgentTraceTool(name)
	}, formatTelegramToolStepDisplay)
	lines := make([]string, 0, len(steps))
	for idx, step := range steps {
		line := formatTelegramToolTraceLine(idx+1, step)
		if strings.TrimSpace(line) == "" {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

func collectTelegramAgentTrace(items []core.ProgressCardEntry) []string {
	steps := buildTelegramToolSteps(items, isTelegramAgentTraceTool, formatTelegramAgentStepDisplay)
	lines := make([]string, 0, len(steps))
	for idx, step := range steps {
		line := formatTelegramAgentTraceLine(idx+1, step)
		if strings.TrimSpace(line) == "" {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

func formatTelegramToolChain(tools []string) string {
	cleaned := make([]string, 0, len(tools))
	for _, tool := range tools {
		tool = strings.TrimSpace(tool)
		if tool != "" {
			cleaned = append(cleaned, tool)
		}
	}
	return strings.Join(cleaned, " → ")
}

func buildTelegramToolSteps(items []core.ProgressCardEntry, include func(string) bool, display func(core.ProgressCardEntry) string) []telegramProgressToolStep {
	steps := make([]telegramProgressToolStep, 0, len(items))
	for _, item := range items {
		switch item.Kind {
		case core.ProgressEntryToolUse:
			name := strings.TrimSpace(item.Tool)
			if name == "" {
				name = "Tool"
			}
			if include != nil && !include(name) {
				continue
			}
			displayName := name
			if display != nil {
				displayName = strings.TrimSpace(display(item))
			}
			if displayName == "" {
				displayName = name
			}
			steps = append(steps, telegramProgressToolStep{Name: name, Display: displayName})
		case core.ProgressEntryToolResult:
			name := strings.TrimSpace(item.Tool)
			if name == "" {
				name = "Tool"
			}
			if include != nil && !include(name) {
				continue
			}
			stepIdx := -1
			for i := len(steps) - 1; i >= 0; i-- {
				if strings.EqualFold(steps[i].Name, name) && !steps[i].Done {
					stepIdx = i
					break
				}
			}
			failed := telegramToolResultFailed(item)
			if stepIdx == -1 {
				displayName := name
				if display != nil {
					displayName = strings.TrimSpace(display(item))
				}
				if displayName == "" {
					displayName = name
				}
				steps = append(steps, telegramProgressToolStep{Name: name, Display: displayName, Done: true, Failed: failed})
			} else {
				steps[stepIdx].Done = true
				steps[stepIdx].Failed = failed
			}
		}
	}
	return steps
}

func formatTelegramToolStepDisplay(item core.ProgressCardEntry) string {
	return strings.TrimSpace(item.Tool)
}

func formatTelegramAgentStepDisplay(item core.ProgressCardEntry) string {
	tool := strings.TrimSpace(item.Tool)
	action, suffix := splitTelegramAgentToolName(tool)
	if action == "" {
		return tool
	}
	target := extractTelegramAgentTraceTarget(item.Text)
	if target == "" {
		target = humanizeTelegramAgentToolSuffix(action, suffix)
	}
	if target == "" {
		return action
	}
	return action + " " + target
}

func formatTelegramAgentTraceLine(_ int, step telegramProgressToolStep) string {
	name := strings.TrimSpace(step.Display)
	if name == "" {
		name = strings.TrimSpace(step.Name)
	}
	if name == "" {
		name = "agent step"
	}
	name = trimTelegramRunes(name, telegramProgressToolNameMaxRune)
	status := "⏳"
	if step.Failed {
		status = "❌"
	} else if step.Done {
		status = "✅"
	}
	return name + " " + status
}

func formatTelegramToolTraceLine(_ int, step telegramProgressToolStep) string {
	name := strings.TrimSpace(step.Display)
	if name == "" {
		name = strings.TrimSpace(step.Name)
	}
	if name == "" {
		name = "Tool"
	}
	name = trimTelegramRunes(name, telegramProgressToolNameMaxRune)
	return name
}

func isTelegramAgentTraceTool(name string) bool {
	action, _ := splitTelegramAgentToolName(name)
	switch action {
	case "delegate", "autonomy", "heartbeat":
		return true
	default:
		return false
	}
}

func splitTelegramAgentToolName(name string) (string, string) {
	name = strings.TrimSpace(strings.ToLower(name))
	if name == "" {
		return "", ""
	}
	replacer := strings.NewReplacer("-", "_", ".", "_", " ", "_", ":", "_")
	normalized := strings.Trim(replacer.Replace(name), "_")
	for _, prefix := range []string{"delegate", "autonomy", "heartbeat"} {
		if normalized == prefix {
			return prefix, ""
		}
		if strings.HasPrefix(normalized, prefix+"_") {
			return prefix, strings.TrimPrefix(normalized, prefix+"_")
		}
	}
	return "", ""
}

func humanizeTelegramAgentToolSuffix(action string, suffix string) string {
	suffix = strings.Trim(suffix, "_-. ")
	if suffix == "" {
		return ""
	}
	switch suffix {
	case "task", "run", "call", "tool", "agent", "invoke", "start", "execute":
		return ""
	}
	parts := strings.FieldsFunc(suffix, func(r rune) bool {
		return r == '_' || r == '-' || r == '.' || r == ':' || r == ' '
	})
	if len(parts) == 0 {
		return ""
	}
	if action == "delegate" && len(parts) > 1 && parts[len(parts)-1] == "agent" {
		return strings.Join(parts[:len(parts)-1], "-") + "-agent"
	}
	return strings.Join(parts, " ")
}

func extractTelegramAgentTraceTarget(text string) string {
	text = strings.TrimSpace(text)
	if text == "" || !strings.HasPrefix(text, "{") {
		return ""
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(text), &payload); err != nil {
		return ""
	}
	for _, key := range []string{
		"agent", "agent_name", "subagent", "worker", "role", "queue",
		"target", "workflow", "job", "mode", "kind", "name", "title", "task_name",
	} {
		if value, ok := payload[key]; ok {
			if target := compactTelegramAgentTraceValue(value); target != "" {
				return target
			}
		}
	}
	return ""
}

func compactTelegramAgentTraceValue(value any) string {
	switch v := value.(type) {
	case string:
		return trimTelegramRunes(strings.TrimSpace(v), 60)
	case float64:
		return strings.TrimSpace(fmt.Sprintf("%.0f", v))
	case bool:
		if v {
			return "true"
		}
		return "false"
	default:
		return ""
	}
}

func telegramToolResultFailed(item core.ProgressCardEntry) bool {
	if item.Success != nil {
		return !*item.Success
	}
	status := strings.ToLower(strings.TrimSpace(item.Status))
	return strings.Contains(status, "fail") || strings.Contains(status, "error") || strings.Contains(status, "cancel")
}

func trimTelegramRunes(text string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return text
	}
	if maxRunes == 1 {
		return "…"
	}
	return string(runes[:maxRunes-1]) + "…"
}

func normalizeTelegramTraceText(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	lines := strings.Split(text, "\n")
	parts := make([]string, 0, len(lines))
	for _, line := range lines {
		parts = append(parts, strings.TrimRight(line, " \t"))
	}
	for len(parts) > 0 && strings.TrimSpace(parts[0]) == "" {
		parts = parts[1:]
	}
	for len(parts) > 0 && strings.TrimSpace(parts[len(parts)-1]) == "" {
		parts = parts[:len(parts)-1]
	}
	return strings.Join(parts, "\n")
}

func telegramProgressFooter(lang core.Language, state core.ProgressCardState, count int) string {
	if count <= 0 {
		return ""
	}
	label := progressTraceStateLabel(lang, state)
	if label == "" {
		label = progressTraceStateLabel(lang, core.ProgressCardStateRunning)
	}
	return fmt.Sprintf("%s | %d %s", label, count, progressTraceToolsLabel(lang, count))
}

func telegramProgressAgentFooter(lang core.Language, state core.ProgressCardState, count int) string {
	if count <= 0 {
		return ""
	}
	label := progressTraceStateLabel(lang, state)
	if label == "" {
		label = progressTraceStateLabel(lang, core.ProgressCardStateRunning)
	}
	return fmt.Sprintf("%s | %d %s", label, count, progressTraceAgentStepsLabel(lang, count))
}

func progressTraceReasoningTitle(lang core.Language) string {
	switch lang {
	case core.LangChinese:
		return "💭 推理轨迹"
	case core.LangTraditionalChinese:
		return "💭 推理軌跡"
	case core.LangJapanese:
		return "💭 推論トレース"
	case core.LangSpanish:
		return "💭 Rastro de razonamiento"
	default:
		return "💭 Reasoning Trace"
	}
}

func progressTraceToolTitle(lang core.Language) string {
	switch lang {
	case core.LangChinese:
		return "🛠 工具轨迹"
	case core.LangTraditionalChinese:
		return "🛠 工具軌跡"
	case core.LangJapanese:
		return "🛠 ツールトレース"
	case core.LangSpanish:
		return "🛠 Rastro de herramientas"
	default:
		return "🛠 Tool Trace"
	}
}

func progressTraceAgentTitle(lang core.Language) string {
	switch lang {
	case core.LangChinese:
		return "🧭 Agent 编排轨迹"
	case core.LangTraditionalChinese:
		return "🧭 Agent 編排軌跡"
	case core.LangJapanese:
		return "🧭 エージェントトレース"
	case core.LangSpanish:
		return "🧭 Rastro de agentes"
	default:
		return "🧭 Agent Trace"
	}
}

func progressReasoningLimitNotice(lang core.Language) string {
	switch lang {
	case core.LangChinese:
		return "… 较早推理轨迹因 Telegram 单条消息长度限制已省略"
	case core.LangTraditionalChinese:
		return "… 較早推理軌跡因 Telegram 單則訊息長度限制已省略"
	case core.LangJapanese:
		return "… Telegram のメッセージ長制限により古い推論トレースを省略しました"
	case core.LangSpanish:
		return "… se omitió razonamiento anterior por el límite de Telegram"
	default:
		return "… earlier reasoning omitted to stay within Telegram's message limit"
	}
}

func progressToolLimitNotice(lang core.Language) string {
	switch lang {
	case core.LangChinese:
		return "… 较早工具因 Telegram 单条消息长度限制已省略"
	case core.LangTraditionalChinese:
		return "… 較早工具因 Telegram 單則訊息長度限制已省略"
	case core.LangJapanese:
		return "… Telegram のメッセージ長制限により古いツールを省略しました"
	case core.LangSpanish:
		return "… se omitieron herramientas anteriores por el límite de Telegram"
	default:
		return "… earlier tools omitted to stay within Telegram's message limit"
	}
}

func progressAgentLimitNotice(lang core.Language) string {
	switch lang {
	case core.LangChinese:
		return "… 较早 Agent 编排步骤因 Telegram 单条消息长度限制已省略"
	case core.LangTraditionalChinese:
		return "… 較早 Agent 編排步驟因 Telegram 單則訊息長度限制已省略"
	case core.LangJapanese:
		return "… Telegram のメッセージ長制限により古いエージェント手順を省略しました"
	case core.LangSpanish:
		return "… se omitieron pasos de agentes anteriores por el límite de Telegram"
	default:
		return "… earlier agent steps omitted to stay within Telegram's message limit"
	}
}

func progressTraceStateLabel(lang core.Language, state core.ProgressCardState) string {
	switch state {
	case core.ProgressCardStateCompleted:
		switch lang {
		case core.LangChinese:
			return "完成"
		case core.LangTraditionalChinese:
			return "完成"
		case core.LangJapanese:
			return "完了"
		case core.LangSpanish:
			return "Hecho"
		default:
			return "Done"
		}
	case core.ProgressCardStateFailed:
		switch lang {
		case core.LangChinese:
			return "失败"
		case core.LangTraditionalChinese:
			return "失敗"
		case core.LangJapanese:
			return "失敗"
		case core.LangSpanish:
			return "Fallido"
		default:
			return "Failed"
		}
	default:
		switch lang {
		case core.LangChinese:
			return "进行中"
		case core.LangTraditionalChinese:
			return "進行中"
		case core.LangJapanese:
			return "進行中"
		case core.LangSpanish:
			return "En curso"
		default:
			return "Running"
		}
	}
}

func progressTraceToolsLabel(lang core.Language, count int) string {
	if count == 1 {
		switch lang {
		case core.LangChinese, core.LangTraditionalChinese:
			return "个工具"
		case core.LangJapanese:
			return "ツール"
		case core.LangSpanish:
			return "herramienta"
		default:
			return "tool"
		}
	}
	switch lang {
	case core.LangChinese, core.LangTraditionalChinese:
		return "个工具"
	case core.LangJapanese:
		return "ツール"
	case core.LangSpanish:
		return "herramientas"
	default:
		return "tools"
	}
}

func progressTraceAgentStepsLabel(lang core.Language, count int) string {
	if count == 1 {
		switch lang {
		case core.LangChinese, core.LangTraditionalChinese:
			return "个 Agent 步骤"
		case core.LangJapanese:
			return "エージェント手順"
		case core.LangSpanish:
			return "paso de agente"
		default:
			return "agent step"
		}
	}
	switch lang {
	case core.LangChinese, core.LangTraditionalChinese:
		return "个 Agent 步骤"
	case core.LangJapanese:
		return "エージェント手順"
	case core.LangSpanish:
		return "pasos de agente"
	default:
		return "agent steps"
	}
}
