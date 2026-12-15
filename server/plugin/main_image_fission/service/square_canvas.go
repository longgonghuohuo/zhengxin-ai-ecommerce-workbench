package service

import (
	"regexp"
	"strings"
)

const squareCanvasInstructions = "【输出画幅】只生成一张1024x1024、宽高相等的1:1正方形商品卡。输入产品图或参考图的长宽比不代表输出画幅。主体及原参考图已有文字区域完整排入方形画布，背景铺满；不因适配画幅新增底栏或删掉原场景；不输出竖版或横版，不裁切、拉伸商品，不生成边框。"

var canvasDimensions = regexp.MustCompile(`\b\d{3,4}\s*[xX×]\s*\d{3,4}\b`)
var canvasRatios = regexp.MustCompile(`\b\d{1,2}\s*[:：]\s*\d{1,2}\b`)
var canvasOrientation = regexp.MustCompile(`(?i)竖版|横版|竖幅|横幅|竖屏|横屏|portrait[ -](?:format|orientation)|landscape[ -](?:format|orientation)`)

// Fix canvas directives only, leaving actual copy and upright product geometry intact.
// Applied both when storing a plan and at the final image-request boundary.
func squareCanvasPrompt(prompt string) string {
	prompt = removePromptSection(prompt, "【输出画幅】")
	section := "【构图与镜头】"
	if start := strings.Index(prompt, section); start >= 0 {
		start += len(section)
		end := len(prompt)
		if next := strings.Index(prompt[start:], "【"); next >= 0 {
			end = start + next
		}
		value := canvasOrientation.ReplaceAllString(prompt[start:end], "1:1正方形")
		value = canvasDimensions.ReplaceAllString(value, "1024x1024")
		value = canvasRatios.ReplaceAllString(value, "1:1")
		prompt = prompt[:start] + value + prompt[end:]
	}
	return strings.TrimSpace(prompt) + "\n" + squareCanvasInstructions
}
