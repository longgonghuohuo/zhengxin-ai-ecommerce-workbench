package external_api

import "testing"

// 模拟网关成片响应：地址挂在 result_url(不在常见键白名单里)，且带一长串签名参数。
const sampleSuccessBody = `{"created_at":1700000000,"model":"sora-v9-pro","progress":100,"result_url":"https://video.example.invalid/demo/project/p/shot/s/r.mp4?X-Tos-Algorithm=TOS4-HMAC-SHA256&X-Tos-Expires=172800&response-content-disposition=attachment","seconds":4,"status":"SUCCESS","task_id":"task_sample"}`

func TestExtractVideoURL_SampleGatewayBody(t *testing.T) {
	got := extractVideoURL([]byte(sampleSuccessBody))
	if got == "" {
		t.Fatal("未能从模拟成片响应中提取视频地址")
	}
	if want := "https://video.example.invalid/demo/project/p/shot/s/r.mp4"; got[:len(want)] != want {
		t.Fatalf("提取到的地址不对: %s", got)
	}
}

func TestExtractVideoURL_IgnoresNonVideo(t *testing.T) {
	// 只有封面图时不应误当成片返回
	if got := extractVideoURL([]byte(`{"status":"SUCCESS","cover":"https://media.example.invalid/a.jpg"}`)); got != "" {
		t.Fatalf("不该把图片当成片: %s", got)
	}
}

func TestLooksLikeVideoURL_QueryString(t *testing.T) {
	if !looksLikeVideoURL("https://media.example.invalid/a.mp4?sig=1&b=2") {
		t.Fatal("带查询串的 mp4 应被识别")
	}
	if looksLikeVideoURL("not-a-url") {
		t.Fatal("非法 URL 不应被识别")
	}
}
