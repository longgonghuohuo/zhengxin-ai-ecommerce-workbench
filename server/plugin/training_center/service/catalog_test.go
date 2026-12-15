package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublicCatalogHasOnlySampleTranscripts(t *testing.T) {
	t.Setenv(transcriptStorageEnv, "")
	courses := ListCourses()
	if len(courses) != 2 || courses[0].ID != "course-02" || courses[1].ID != "course-01" || courses[0].Date <= courses[1].Date {
		t.Fatal("两门示例课程应按日期倒序显示")
	}
	for _, summary := range courses {
		if !strings.HasPrefix(summary.Title, "示例课") || summary.Date == "" || summary.ReplayURL != "" {
			t.Fatalf("课程 %s 应明确标示为仅含文字稿的示例", summary.ID)
		}
		course, err := GetCourse(summary.ID)
		if err != nil || len(course.Transcript) == 0 || course.ReplayPassword != "" {
			t.Fatalf("示例课程 %s 内容不符合预期: %v", summary.ID, err)
		}
	}
	data, err := ExportAllTranscriptsMarkdown()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "课程回放") || strings.Contains(string(data), "回放密码") {
		t.Fatal("纯文字稿不应导出无效的回放信息")
	}
}

func TestReplayDetailsRequireBothFieldsAndOmitPasswordFromSummary(t *testing.T) {
	t.Setenv(transcriptStorageEnv, "")
	entry := catalog[0]
	expectation := transcriptExpectations[entry.ID]
	entry.ReplayURL = "https://example.invalid/replay"
	if _, err := loadCourse(entry, expectation); err == nil {
		t.Fatal("含回放链接的课程需要密码")
	}
	entry.replayPassword = "TEST1234"
	detail, err := loadCourse(entry, expectation)
	if err != nil || detail.ReplayPassword != entry.replayPassword {
		t.Fatalf("回放信息读取失败: %v", err)
	}
	encoded, err := json.Marshal(detail.CourseSummary)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"replayPassword", "transcript", entry.replayPassword} {
		if strings.Contains(string(encoded), field) {
			t.Fatal("课程摘要不应包含回放密码或文字稿")
		}
	}
	entry.ReplayURL = ""
	if _, err := loadCourse(entry, expectation); err == nil {
		t.Fatal("只有密码没有链接时应报错")
	}
}

func TestReplayPasswordValidationRejectsMissingOrUnexpectedValues(t *testing.T) {
	for _, password := range []string{"", " TEST", "TE-ST", "密码"} {
		if err := validateReplayPassword("course-test", password); err == nil {
			t.Fatalf("异常回放密码 %q 应被拒绝", password)
		}
	}
	if err := validateReplayPassword("course-test", "TEST1234"); err != nil {
		t.Fatalf("字母数字回放密码应通过: %v", err)
	}
}

func TestTranscriptManifestMatchesEveryCatalogEntry(t *testing.T) {
	if len(transcriptExpectations) != len(catalog) {
		t.Fatalf("课程和文字稿校验清单数量不一致: %d / %d", len(catalog), len(transcriptExpectations))
	}

	totalSegments := 0
	hashes := make(map[string]struct{}, len(catalog))
	fileNames := make(map[string]struct{}, len(catalog))
	for _, entry := range catalog {
		expectation, ok := transcriptExpectations[entry.ID]
		if !ok {
			t.Fatalf("课程 %s 缺少文字稿校验信息", entry.ID)
		}
		if expectation.Segments <= 0 || expectation.FirstTimestamp == "" || expectation.LastTimestamp == "" {
			t.Fatalf("课程 %s 的文字稿校验信息不完整", entry.ID)
		}
		decoded, err := hex.DecodeString(expectation.SHA256)
		if err != nil || len(decoded) != sha256.Size {
			t.Fatalf("课程 %s 的 SHA-256 无效", entry.ID)
		}
		if _, exists := hashes[expectation.SHA256]; exists {
			t.Fatalf("课程 %s 的文字稿校验指纹重复", entry.ID)
		}
		if entry.transcriptFile != entry.ID+".txt" {
			t.Fatalf("课程 %s 的文字稿文件名不稳定: %s", entry.ID, entry.transcriptFile)
		}
		if _, exists := fileNames[entry.transcriptFile]; exists {
			t.Fatalf("课程 %s 的文字稿文件名重复", entry.ID)
		}
		hashes[expectation.SHA256] = struct{}{}
		fileNames[entry.transcriptFile] = struct{}{}
		totalSegments += expectation.Segments
	}
	if totalSegments != 6 {
		t.Fatalf("两门示例课应合计 6 段文字稿，实际 %d 段", totalSegments)
	}
}

func TestEmbeddedContentMatchesManifest(t *testing.T) {
	t.Setenv(transcriptStorageEnv, "")
	if err := ValidateStorageIsolation(""); err != nil {
		t.Fatalf("内置文字稿不依赖公开文件目录: %v", err)
	}
	if err := ValidateAllContent(); err != nil {
		t.Fatalf("内置示例文字稿应全部通过校验: %v", err)
	}
}

func TestLoadCourseReadsOnlyPrivateValidatedContent(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv(transcriptStorageEnv, root)

	source := []byte("讲师(00:00:01): 第一行\n第二行\n学员(00:00:05): 问题")
	fileName := "course-test.txt"
	if err := os.WriteFile(filepath.Join(root, fileName), source, 0o600); err != nil {
		t.Fatal(err)
	}
	checksum := sha256.Sum256(source)
	entry := catalogEntry{
		CourseSummary: CourseSummary{
			ID:        "course-test",
			Title:     "测试课程",
			Date:      "2026.08.25",
			ReplayURL: "https://example.invalid/replay/new",
		},
		replayPassword: "TEST1234",
		transcriptFile: fileName,
	}
	expectation := transcriptExpectation{
		SHA256:         hex.EncodeToString(checksum[:]),
		Segments:       2,
		FirstTimestamp: "00:00:01",
		LastTimestamp:  "00:00:05",
	}

	course, err := loadCourse(entry, expectation)
	if err != nil {
		t.Fatal(err)
	}
	if len(course.Transcript) != 2 || course.Transcript[0].Content != "第一行 第二行" {
		t.Fatalf("文字稿解析不正确: %#v", course.Transcript)
	}

	if err := os.Chmod(filepath.Join(root, fileName), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadCourse(entry, expectation); err == nil || !strings.Contains(err.Error(), "权限过宽") {
		t.Fatalf("权限过宽的文字稿应被拒绝，实际 %v", err)
	}
}

func TestLoadCourseRejectsChangedContent(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv(transcriptStorageEnv, root)

	fileName := "course-test.txt"
	if err := os.WriteFile(
		filepath.Join(root, fileName),
		[]byte("讲师(00:00:01): 被修改的内容"),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	entry := catalogEntry{
		CourseSummary:  CourseSummary{ID: "course-test", ReplayURL: "https://example.invalid/replay/test"},
		replayPassword: "TEST1234",
		transcriptFile: fileName,
	}
	expectation := transcriptExpectation{
		SHA256:         strings.Repeat("0", sha256.Size*2),
		Segments:       1,
		FirstTimestamp: "00:00:01",
		LastTimestamp:  "00:00:01",
	}
	if _, err := loadCourse(entry, expectation); err == nil || !strings.Contains(err.Error(), "校验指纹不一致") {
		t.Fatalf("被修改的文字稿应被拒绝，实际 %v", err)
	}
}

func TestValidateStorageIsolationRejectsPublicOverlap(t *testing.T) {
	root := t.TempDir()
	privateRoot := filepath.Join(root, "private", "training-center")
	if err := os.MkdirAll(privateRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv(transcriptStorageEnv, privateRoot)

	for _, publicPath := range []string{root, filepath.Join(root, "private"), privateRoot} {
		if err := ValidateStorageIsolation(publicPath); err == nil || !strings.Contains(err.Error(), "目录重叠") {
			t.Fatalf("公开目录 %s 覆盖培训资料时应被拒绝，实际 %v", publicPath, err)
		}
	}

	publicSibling := filepath.Join(root, "uploads", "file")
	if err := os.MkdirAll(publicSibling, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := ValidateStorageIsolation(publicSibling); err != nil {
		t.Fatalf("互不重叠的目录应通过校验: %v", err)
	}
}

func TestParseTranscriptRejectsSensitiveIdentifiersWithoutEchoingThem(t *testing.T) {
	tests := []struct {
		name   string
		value  string
		reason string
	}{
		{name: "phone", value: "13" + strings.Repeat("8", 9), reason: "手机号"},
		{name: "email", value: "person" + "@" + "example.com", reason: "邮箱"},
		{name: "identity", value: strings.Repeat("1", 17) + "X", reason: "身份证号"},
		{name: "bank-card", value: strings.Repeat("6", 16), reason: "银行卡号"},
		{name: "credential", value: "密码" + "：" + strings.Repeat("a", 8), reason: "访问凭证"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := "讲师(00:00:01): " + test.value
			_, err := parseTranscript("course-test", source)
			if err == nil || !strings.Contains(err.Error(), test.reason) {
				t.Fatalf("敏感标识应被拒绝，实际 %v", err)
			}
			if strings.Contains(err.Error(), test.value) {
				t.Fatal("校验错误不得回显敏感原值")
			}
		})
	}
}

func TestGetCourseRejectsUnknownID(t *testing.T) {
	_, err := GetCourse("missing")
	if !errors.Is(err, ErrCourseNotFound) {
		t.Fatalf("未知课程应返回 ErrCourseNotFound，实际 %v", err)
	}
}

func TestExportAllTranscriptsMarkdownUsesCatalogOrder(t *testing.T) {
	entries := []catalogEntry{
		{CourseSummary: CourseSummary{ID: "course-new"}},
		{CourseSummary: CourseSummary{ID: "course-old"}},
	}
	expectations := map[string]transcriptExpectation{
		"course-new": {},
		"course-old": {},
	}
	courses := map[string]Course{
		"course-new": {
			CourseSummary: CourseSummary{
				ID:        "course-new",
				Title:     "新课程",
				Date:      "2026.08.07",
				ReplayURL: "https://example.invalid/replay/new",
			},
			ReplayPassword: "TEST1234",
			Transcript:     []TranscriptSection{{Timestamp: "00:00:01", Speaker: "讲师", Content: "新课程正文"}},
		},
		"course-old": {
			CourseSummary: CourseSummary{
				ID:        "course-old",
				Title:     "旧课程",
				Date:      "2026.04.02",
				ReplayURL: "https://example.invalid/replay/old",
			},
			ReplayPassword: "TEST5678",
			Transcript:     []TranscriptSection{{Timestamp: "00:00:02", Speaker: "学员", Content: "旧课程正文"}},
		},
	}

	data, err := exportAllTranscriptsMarkdown(
		entries,
		expectations,
		func(entry catalogEntry, _ transcriptExpectation) (Course, error) {
			return courses[entry.ID], nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	for _, required := range []string{
		"# 培训中心课程文稿",
		"## 2026.08.07 新课程",
		"[课程回放](https://example.invalid/replay/new)",
		"回放密码：TEST1234",
		"**00:00:01 · 讲师**",
		"新课程正文",
		"## 2026.04.02 旧课程",
		"回放密码：TEST5678",
		"旧课程正文",
	} {
		if !strings.Contains(content, required) {
			t.Fatalf("导出文稿缺少 %q: %s", required, content)
		}
	}
	if strings.Index(content, "新课程正文") > strings.Index(content, "旧课程正文") {
		t.Fatal("导出文稿应沿用课程目录的最新在前顺序")
	}
}

func TestExportAllTranscriptsMarkdownNeverReturnsPartialFile(t *testing.T) {
	entries := []catalogEntry{
		{CourseSummary: CourseSummary{ID: "course-ok"}},
		{CourseSummary: CourseSummary{ID: "course-broken"}},
	}
	expectations := map[string]transcriptExpectation{
		"course-ok":     {},
		"course-broken": {},
	}
	data, err := exportAllTranscriptsMarkdown(
		entries,
		expectations,
		func(entry catalogEntry, _ transcriptExpectation) (Course, error) {
			if entry.ID == "course-broken" {
				return Course{}, errors.New("source unavailable")
			}
			return Course{CourseSummary: entry.CourseSummary}, nil
		},
	)
	if err == nil {
		t.Fatal("任一课程读取失败时整次导出必须失败")
	}
	if data != nil {
		t.Fatal("导出失败时不得返回半份文件")
	}
}
