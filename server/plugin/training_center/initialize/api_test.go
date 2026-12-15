package initialize

import "testing"

func TestTrainingCenterAPIsAreExactReadOnlyPaths(t *testing.T) {
	apis := trainingCenterAPIs()
	if len(apis) != 3 {
		t.Fatalf("培训中心应注册 3 个 API，实际 %d 个", len(apis))
	}
	expected := map[string]bool{
		"/trainingCenter/getCourseList":        false,
		"/trainingCenter/getCourse":            false,
		"/trainingCenter/exportAllTranscripts": false,
	}
	for _, api := range apis {
		if api.Method != "GET" {
			t.Fatalf("培训中心不应注册写接口: %s %s", api.Method, api.Path)
		}
		if _, ok := expected[api.Path]; !ok {
			t.Fatalf("发现未约定的培训中心 API: %s", api.Path)
		}
		expected[api.Path] = true
	}
}
