package smtp

import (
	"fmt"
	"html"
	"net/url"
	"strings"

	"github.com/dujiao-next/internal/shared/mailbrand"
)

// 浅色卡片式 HTML 邮件模板（2026-12-22 定版）：白底渐变、圆角卡片、品牌头、
// 重点信息大字卡。纯文本版始终保留，HTML 只是 multipart/alternative 的富文本版。
// 配色按品牌自动选：订订猫清新绿/银灰，充鸭鸭蓝色，其余站点用中性蓝。

type mailTheme struct {
	pageBg          string
	cardBg          string
	border          string
	divider         string
	logoFrom        string
	logoTo          string
	title           string
	text            string
	muted           string
	accent          string
	accentDark      string
	highlightBg     string
	highlightBorder string
	emoji           string
}

func themeForBrand(brand mailbrand.Brand) mailTheme {
	name := brand.SiteName + " " + brand.FromName
	host := hostOf(brand.SiteURL)
	if strings.Contains(name, "猫") || strings.Contains(strings.ToLower(name), "cat") || strings.HasPrefix(host, "sub.") {
		return mailTheme{
			pageBg: "#eef6f1", cardBg: "linear-gradient(135deg,#ffffff,#f2faf5)",
			border: "#d3e8da", divider: "#e0efe5",
			logoFrom: "#34d399", logoTo: "#059669",
			title: "#123528", text: "#4c6a5c", muted: "#87a695",
			accent: "#059669", accentDark: "#047857",
			highlightBg: "linear-gradient(135deg,#ecfdf5,#d1fae5)", highlightBorder: "#a7f3d0",
			emoji: "🐱",
		}
	}
	emoji := "✉️"
	if strings.Contains(name, "鸭") || strings.Contains(strings.ToLower(name), "duck") || strings.HasPrefix(host, "ya.") || host == "cyy.app" || strings.HasSuffix(host, ".cyy.app") {
		emoji = "🦆"
	}
	return mailTheme{
		pageBg: "#eef4fb", cardBg: "linear-gradient(135deg,#ffffff,#f3f8ff)",
		border: "#dbe7f5", divider: "#e3edf8",
		logoFrom: "#38bdf8", logoTo: "#2563eb",
		title: "#0f2a4a", text: "#5b748f", muted: "#8aa3bd",
		accent: "#2563eb", accentDark: "#1d4ed8",
		highlightBg: "linear-gradient(135deg,#eff6ff,#e0f2fe)", highlightBorder: "#bfdbfe",
		emoji: emoji,
	}
}

func hostOf(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if u, err := url.Parse(raw); err == nil && u.Host != "" {
		return strings.ToLower(u.Host)
	}
	return strings.ToLower(strings.TrimPrefix(strings.TrimPrefix(raw, "https://"), "http://"))
}

// mailDelivery 交付内容（CDK/兑换码）：单独渲染成大字加粗卡，与订单信息、
// 使用说明分开；每行独立成块并 user-select:all，点按/长按即全选该行复制，
// 避免连标签说明一起复制出错。邮件客户端不执行 JS，无法做真复制按钮。
type mailDelivery struct {
	Label   string
	Hint    string
	Content string
}

// buildHTMLEmail 把纯文本正文渲染进品牌卡片。highlight 非空时（如验证码）
// 在正文上方渲染大字重点卡，并从正文段落中去掉单独成行的该值避免重复。
// delivery.Content 非空时渲染交付大字卡，并从正文里去掉同一份交付文本，
// 避免正文里再出现一份小字版。
func buildHTMLEmail(subject, body string, brand mailbrand.Brand, highlight string, delivery mailDelivery) string {
	theme := themeForBrand(brand)
	siteName := strings.TrimSpace(brand.SiteName)
	if siteName == "" {
		siteName = strings.TrimSpace(brand.FromName)
	}
	title := strings.TrimSpace(subject)
	if siteName != "" {
		title = strings.TrimSpace(strings.TrimPrefix(title, siteName+" - "))
		title = strings.TrimSpace(strings.TrimPrefix(title, siteName+"-"))
	}
	if siteName == "" {
		siteName = title
	}
	host := hostOf(brand.SiteURL)

	var b strings.Builder
	b.WriteString("<!doctype html><html><head><meta charset=\"utf-8\">")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"></head>")
	fmt.Fprintf(&b, "<body style=\"margin:0;background:%s;font-family:-apple-system,'PingFang SC','Microsoft YaHei',sans-serif\">", theme.pageBg)
	b.WriteString("<div style=\"max-width:640px;margin:32px auto;padding:0 16px\">")
	fmt.Fprintf(&b, "<div style=\"background:%s;border:1px solid %s;border-radius:24px;overflow:hidden;box-shadow:0 18px 50px rgba(15,42,74,.12)\">", theme.cardBg, theme.border)

	// 品牌头
	fmt.Fprintf(&b, "<div style=\"padding:22px 32px;border-bottom:1px solid %s\">", theme.divider)
	b.WriteString("<table role=\"presentation\" width=\"100%\" cellpadding=\"0\" cellspacing=\"0\"><tr>")
	fmt.Fprintf(&b, "<td width=\"50\"><div style=\"width:38px;height:38px;border-radius:12px;background:linear-gradient(135deg,%s,%s);font-size:20px;text-align:center;line-height:38px\">%s</div></td>",
		theme.logoFrom, theme.logoTo, theme.emoji)
	fmt.Fprintf(&b, "<td style=\"font-size:19px;font-weight:700;color:%s\">%s</td>", theme.title, html.EscapeString(siteName))
	if host != "" {
		fmt.Fprintf(&b, "<td align=\"right\" style=\"font-size:12px;color:%s\">%s</td>", theme.muted, html.EscapeString(host))
	}
	b.WriteString("</tr></table></div>")

	// 正文
	b.WriteString("<div style=\"padding:36px 32px 8px\">")
	fmt.Fprintf(&b, "<h1 style=\"margin:0 0 16px;font-size:26px;line-height:1.35;color:%s\">%s</h1>", theme.title, html.EscapeString(title))
	if strings.TrimSpace(highlight) != "" {
		fmt.Fprintf(&b, "<div style=\"margin:8px 0 24px;background:%s;border:1px solid %s;border-radius:18px;padding:26px;text-align:center\">"+
			"<span style=\"font-size:42px;font-weight:800;letter-spacing:12px;color:%s\">%s</span></div>",
			theme.highlightBg, theme.highlightBorder, theme.accentDark, html.EscapeString(strings.TrimSpace(highlight)))
	}
	if strings.TrimSpace(delivery.Content) != "" {
		b.WriteString(renderDeliveryCard(delivery, theme))
	}
	b.WriteString(renderBodyHTML(body, theme, highlight, delivery.Content))
	b.WriteString("</div>")

	// 页脚
	fmt.Fprintf(&b, "<div style=\"padding:20px 32px 28px;border-top:1px solid %s;color:%s;font-size:13px;line-height:1.7\">", theme.divider, theme.muted)
	if strings.TrimSpace(brand.SiteURL) != "" {
		fmt.Fprintf(&b, "<a href=\"%s\" style=\"color:%s;text-decoration:none;font-weight:600\">%s</a>",
			html.EscapeString(strings.TrimSpace(brand.SiteURL)), theme.accent, html.EscapeString(strings.TrimSpace(brand.SiteURL)))
	}
	if strings.TrimSpace(brand.ReplyTo) != "" {
		fmt.Fprintf(&b, "<br>%s", html.EscapeString(strings.TrimSpace(brand.ReplyTo)))
	}
	b.WriteString("</div></div></div></body></html>")
	return b.String()
}

// renderDeliveryCard 交付大字卡：CDK/兑换码逐行独立大字加粗，与其他信息分开。
// 子订单分组头（[订单号]）只作小字标签；过长的行（如人工交付说明）降字号左对齐，
// 仍加粗成块。每行 user-select:all，复制时只选中该行本身。
func renderDeliveryCard(delivery mailDelivery, theme mailTheme) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<div style=\"margin:8px 0 24px;background:%s;border:1px solid %s;border-radius:18px;padding:20px 20px 12px\">",
		theme.highlightBg, theme.highlightBorder)
	if label := strings.TrimSpace(delivery.Label); label != "" {
		fmt.Fprintf(&b, "<div style=\"margin:0 0 12px;font-size:13px;font-weight:700;letter-spacing:2px;color:%s\">%s</div>",
			theme.accentDark, html.EscapeString(label))
	}
	for _, rawLine := range strings.Split(delivery.Content, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			fmt.Fprintf(&b, "<div style=\"margin:6px 0 8px;font-size:12px;color:%s\">%s</div>",
				theme.muted, html.EscapeString(line))
			continue
		}
		size, align := 20, "center"
		if len([]rune(line)) > 64 {
			size, align = 16, "left"
		}
		fmt.Fprintf(&b, "<div style=\"margin:0 0 10px;background:#ffffff;border:1px solid %s;border-radius:14px;padding:16px 12px;"+
			"font-family:ui-monospace,Menlo,Consolas,monospace;font-size:%dpx;font-weight:800;letter-spacing:0.5px;line-height:1.5;"+
			"text-align:%s;color:%s;word-break:break-all;user-select:all;-webkit-user-select:all\">%s</div>",
			theme.highlightBorder, size, align, theme.title, html.EscapeString(line))
	}
	if hint := strings.TrimSpace(delivery.Hint); hint != "" {
		fmt.Fprintf(&b, "<div style=\"margin:2px 0 8px;font-size:12px;line-height:1.6;text-align:center;color:%s\">%s</div>",
			theme.muted, html.EscapeString(hint))
	}
	b.WriteString("</div>")
	return b.String()
}

// renderBodyHTML 纯文本段落转 HTML：标签：值 行渲染成信息行，
// 其余段落保留换行；交付内容等长文本自动等宽块呈现。
// deliveryContent 已由大字卡单独呈现时，从正文去掉同一份文本及其空标签行。
func renderBodyHTML(body string, theme mailTheme, highlight string, deliveryContent string) string {
	if content := strings.TrimSpace(deliveryContent); content != "" {
		body = strings.Replace(body, content, "", 1)
	}
	body = strings.TrimSpace(body)
	if body == "" {
		return ""
	}
	var b strings.Builder
	paragraphs := strings.Split(body, "\n\n")
	for _, para := range paragraphs {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}
		// 交付文本被大字卡抽走后剩下的空标签行（如「交付内容：」）不再单独出现
		if strings.TrimSpace(deliveryContent) != "" && isDeliveryLabelOnly(para) {
			continue
		}
		lines := strings.Split(para, "\n")
		// 全部是「标签：值」短行时渲染信息表
		if len(lines) >= 2 && allLabelLines(lines) {
			fmt.Fprintf(&b, "<div style=\"background:#ffffff;border:1px solid %s;border-radius:16px;padding:8px 20px;margin:0 0 18px\">", theme.divider)
			for i, line := range lines {
				label, value := splitLabelLine(line)
				border := ""
				if i < len(lines)-1 {
					border = fmt.Sprintf("border-bottom:1px solid %s;", theme.divider)
				}
				fmt.Fprintf(&b, "<div style=\"padding:10px 0;%sfont-size:14px;line-height:1.6\">"+
					"<span style=\"color:%s\">%s</span>"+
					"<span style=\"float:right;font-weight:600;color:%s;word-break:break-all\">%s</span></div>",
					border, theme.muted, html.EscapeString(label), theme.title, html.EscapeString(value))
			}
			b.WriteString("</div>")
			continue
		}
		// 含验证码的行已被大字卡覆盖时，保留说明文字即可
		text := para
		if strings.TrimSpace(highlight) != "" {
			text = strings.ReplaceAll(text, strings.TrimSpace(highlight), "")
			text = strings.TrimSpace(strings.TrimRight(text, "：: "))
			if text == "" {
				continue
			}
		}
		if isCodeLikeBlock(para) {
			fmt.Fprintf(&b, "<div style=\"background:%s;border:1px solid %s;border-radius:16px;padding:18px 20px;margin:0 0 18px;"+
				"font-family:ui-monospace,Menlo,Consolas,monospace;font-size:14px;line-height:1.8;color:%s;white-space:pre-wrap;word-break:break-all\">%s</div>",
				theme.highlightBg, theme.highlightBorder, theme.title, html.EscapeString(para))
			continue
		}
		fmt.Fprintf(&b, "<p style=\"margin:0 0 18px;color:%s;font-size:15px;line-height:1.8;white-space:pre-wrap;word-break:break-word\">%s</p>",
			theme.text, linkifyEscaped(text, theme))
	}
	return b.String()
}

func isDeliveryLabelOnly(para string) bool {
	label := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(para), "：:"))
	switch label {
	case "交付内容", "交付內容", "Delivery content":
		return true
	}
	return false
}

func allLabelLines(lines []string) bool {
	for _, line := range lines {
		label, value := splitLabelLine(line)
		if label == "" || value == "" || len([]rune(label)) > 16 || len([]rune(line)) > 90 {
			return false
		}
	}
	return true
}

func splitLabelLine(line string) (string, string) {
	line = strings.TrimSpace(line)
	for _, sep := range []string{"：", ": "} {
		if i := strings.Index(line, sep); i > 0 {
			return strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+len(sep):])
		}
	}
	return "", ""
}

// isCodeLikeBlock 交付内容/卡密类多行文本：多行且多数行不含中文标点句式。
func isCodeLikeBlock(para string) bool {
	lines := strings.Split(strings.TrimSpace(para), "\n")
	if len(lines) < 2 {
		return false
	}
	codeLike := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if !strings.ContainsAny(line, "。；") && len([]rune(line)) <= 120 {
			codeLike++
		}
	}
	return codeLike >= 2 && codeLike == len(lines)
}

func linkifyEscaped(text string, theme mailTheme) string {
	escaped := html.EscapeString(text)
	// 只链接化 http(s) 裸链接，文本已转义不会引入标签注入。
	fields := strings.Fields(escaped)
	for i, f := range fields {
		if strings.HasPrefix(f, "http://") || strings.HasPrefix(f, "https://") {
			fields[i] = fmt.Sprintf("<a href=\"%s\" style=\"color:%s;text-decoration:none;font-weight:600\">%s</a>", f, theme.accent, f)
		}
	}
	if len(fields) == 0 {
		return escaped
	}
	// Fields 会吃掉换行，含换行时退回转义原文保留 pre-wrap。
	if strings.Contains(text, "\n") {
		return escaped
	}
	return strings.Join(fields, " ")
}
