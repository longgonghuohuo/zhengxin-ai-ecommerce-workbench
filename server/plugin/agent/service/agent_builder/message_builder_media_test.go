package agent_builder

import (
	"context"
	"strings"
	"testing"

	"github.com/cloudwego/eino/schema"
)

// 找到第一个指定类型的分片
func findPart(parts []schema.ChatMessagePart, t schema.ChatMessagePartType) *schema.ChatMessagePart {
	for i := range parts {
		if parts[i].Type == t {
			return &parts[i]
		}
	}
	return nil
}

// 视频 / 音频载荷必须原样带过去：漏抄会让协议转换层报
// "VideoURL field must not be nil when Type is ChatMessagePartTypeVideoURL"
func TestRequestToMultiContent_KeepsVideoAndAudio(t *testing.T) {
	in := []schema.ChatMessagePart{
		{Type: schema.ChatMessagePartTypeText, Text: "看看这个视频"},
		{Type: schema.ChatMessagePartTypeVideoURL, VideoURL: &schema.ChatMessageVideoURL{URL: "https://cdn/x.mp4", MIMEType: "video/mp4"}},
		{Type: schema.ChatMessagePartTypeAudioURL, AudioURL: &schema.ChatMessageAudioURL{URL: "https://cdn/x.mp3"}},
	}
	out := RequestToMultiContent(in)

	video := findPart(out, schema.ChatMessagePartTypeVideoURL)
	if video == nil || video.VideoURL == nil {
		t.Fatalf("video_url 分片的 VideoURL 丢了: %+v", out)
	}
	if video.VideoURL.URL != "https://cdn/x.mp4" || video.VideoURL.MIMEType != "video/mp4" {
		t.Errorf("VideoURL 内容不对: %+v", video.VideoURL)
	}
	if video.VideoURL == in[1].VideoURL {
		t.Error("VideoURL 应是深拷贝，不能与入参共享指针")
	}

	audio := findPart(out, schema.ChatMessagePartTypeAudioURL)
	if audio == nil || audio.AudioURL == nil || audio.AudioURL.URL != "https://cdn/x.mp3" {
		t.Fatalf("audio_url 分片的 AudioURL 丢了: %+v", out)
	}
}

// ImageURL 的 Detail / MIMEType 等附属字段同样不能在拷贝中丢失
func TestRequestToMultiContent_KeepsImageDetail(t *testing.T) {
	in := []schema.ChatMessagePart{
		{Type: schema.ChatMessagePartTypeImageURL, ImageURL: &schema.ChatMessageImageURL{
			URL: "https://cdn/x.png", Detail: schema.ImageURLDetailHigh, MIMEType: "image/png",
		}},
	}
	out := RequestToMultiContent(in)
	if out[0].ImageURL == nil {
		t.Fatal("ImageURL 丢了")
	}
	if out[0].ImageURL.Detail != schema.ImageURLDetailHigh || out[0].ImageURL.MIMEType != "image/png" {
		t.Errorf("ImageURL 附属字段丢失: %+v", out[0].ImageURL)
	}
}

// 当轮消息里的视频要活着走到 LLM；file_url 仍按原逻辑降级成文本
func TestConvertFileUrlToText_KeepsVideo(t *testing.T) {
	parts := []schema.ChatMessagePart{
		{Type: schema.ChatMessagePartTypeText, Text: "按这个模板换装"},
		{Type: schema.ChatMessagePartTypeVideoURL, VideoURL: &schema.ChatMessageVideoURL{URL: "https://cdn/x.mp4"}},
	}
	out := ConvertFileUrlToText(context.Background(), parts, "test-session", nil)
	video := findPart(out, schema.ChatMessagePartTypeVideoURL)
	if video == nil || video.VideoURL == nil || video.VideoURL.URL != "https://cdn/x.mp4" {
		t.Fatalf("VideoURL 在降级处理中丢了: %+v", out)
	}
}

// ProcessUserContent 端到端：processedMessage 里视频分片必须完整
func TestProcessUserContent_KeepsVideo(t *testing.T) {
	content := []schema.ChatMessagePart{
		{Type: schema.ChatMessagePartTypeText, Text: "第一个视频是人物固定模板"},
		{Type: schema.ChatMessagePartTypeVideoURL, VideoURL: &schema.ChatMessageVideoURL{URL: "https://cdn/x.mp4"}},
	}
	original, processed := ProcessUserContent(context.Background(), content, "test-session", nil)
	for label, msg := range map[string]*schema.Message{"original": original, "processed": processed} {
		video := findPart(msg.MultiContent, schema.ChatMessagePartTypeVideoURL)
		if video == nil || video.VideoURL == nil || video.VideoURL.URL != "https://cdn/x.mp4" {
			t.Errorf("%sMessage 的 VideoURL 丢了: %+v", label, msg.MultiContent)
		}
	}
}

// 历史消息里的视频载荷不能被拷贝丢掉
func TestProcessHistoryMessages_KeepsVideo(t *testing.T) {
	msgs := []*schema.Message{
		{Role: schema.User, MultiContent: []schema.ChatMessagePart{
			{Type: schema.ChatMessagePartTypeText, Text: "模板视频"},
			{Type: schema.ChatMessagePartTypeVideoURL, VideoURL: &schema.ChatMessageVideoURL{URL: "https://cdn/x.mp4"}},
		}},
	}
	ProcessHistoryMessages(context.Background(), msgs)
	video := findPart(msgs[0].MultiContent, schema.ChatMessagePartTypeVideoURL)
	if video == nil || video.VideoURL == nil || video.VideoURL.URL != "https://cdn/x.mp4" {
		t.Fatalf("历史里的 VideoURL 丢了: %+v", msgs[0].MultiContent)
	}
}

// 断言分片里不存在「有 type 无载荷」的坏分片
func assertNoNilMedia(t *testing.T, parts []schema.ChatMessagePart, label string) {
	t.Helper()
	for i, p := range parts {
		switch p.Type {
		case schema.ChatMessagePartTypeImageURL:
			if p.ImageURL == nil {
				t.Errorf("%s: part[%d] image_url 载荷为空", label, i)
			}
		case schema.ChatMessagePartTypeAudioURL:
			if p.AudioURL == nil {
				t.Errorf("%s: part[%d] audio_url 载荷为空", label, i)
			}
		case schema.ChatMessagePartTypeVideoURL:
			if p.VideoURL == nil {
				t.Errorf("%s: part[%d] video_url 载荷为空", label, i)
			}
		case schema.ChatMessagePartTypeFileURL:
			if p.FileURL == nil {
				t.Errorf("%s: part[%d] file_url 载荷为空", label, i)
			}
		case schema.ChatMessagePartTypeText:
			if p.Text == "" {
				t.Errorf("%s: part[%d] 是空 text 分片", label, i)
			}
		}
	}
}

// 库里存量脏数据：type=video_url 但没有载荷。必须降级成非空文本，而不是让整轮对话失败
func TestProcessHistoryMessages_SanitizesBrokenVideoPart(t *testing.T) {
	msgs := []*schema.Message{
		{Role: schema.User, MultiContent: []schema.ChatMessagePart{
			{Type: schema.ChatMessagePartTypeText, Text: "用这个模板"},
			{Type: schema.ChatMessagePartTypeVideoURL}, // 早期版本落库丢了 VideoURL
		}},
	}
	ProcessHistoryMessages(context.Background(), msgs)
	assertNoNilMedia(t, msgs[0].MultiContent, "history(dirty)")
	if !strings.Contains(msgs[0].Content+partsText(msgs[0].MultiContent), "视频附件") {
		t.Errorf("坏分片未降级为可读占位文本: %+v msg=%+v", msgs[0].MultiContent, msgs[0].Content)
	}
}

// 当轮请求里的坏分片同样要被降级
func TestConvertFileUrlToText_SanitizesBrokenVideoPart(t *testing.T) {
	parts := []schema.ChatMessagePart{
		{Type: schema.ChatMessagePartTypeText, Text: "继续"},
		{Type: schema.ChatMessagePartTypeVideoURL},
	}
	out := ConvertFileUrlToText(context.Background(), parts, "test-session", nil)
	assertNoNilMedia(t, out, "user(dirty)")
}

func partsText(parts []schema.ChatMessagePart) string {
	var sb strings.Builder
	for _, p := range parts {
		sb.WriteString(p.Text)
		sb.WriteString("\n")
	}
	return sb.String()
}
