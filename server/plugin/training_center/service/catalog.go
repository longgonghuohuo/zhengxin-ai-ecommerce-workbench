package service

import (
	"crypto/sha256"
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	transcriptStorageEnv = "NUWA_TRAINING_CENTER_STORAGE_PATH"
	maxTranscriptBytes   = 5 << 20
)

// The default transcript source is compiled into the protected backend. This
// keeps the content out of public frontend assets and removes a separate
// production file-upload step. Operators can still set transcriptStorageEnv to
// use a locked-down external directory when replacing content independently.
//
//go:embed content/course-*.txt
var embeddedTranscripts embed.FS

var ErrCourseNotFound = errors.New("课程不存在")

type TranscriptSection struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp,omitempty"`
	Speaker   string `json:"speaker,omitempty"`
	Content   string `json:"content"`
}

type CourseSummary struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Date      string `json:"date"`
	ReplayURL string `json:"replayUrl"`
}

type Course struct {
	CourseSummary
	ReplayPassword string              `json:"replayPassword"`
	Transcript     []TranscriptSection `json:"transcript"`
}

type catalogEntry struct {
	CourseSummary
	replayPassword string
	transcriptFile string
}

type transcriptExpectation struct {
	SHA256         string
	Segments       int
	FirstTimestamp string
	LastTimestamp  string
}

var transcriptLinePattern = regexp.MustCompile("^(.+?)\\((\\d{2}:\\d{2}:\\d{2})\\):\\s*(.*)$")
var replayPasswordPattern = regexp.MustCompile(`^[A-Za-z0-9]+$`)

var transcriptPrivacyPatterns = []struct {
	name    string
	pattern *regexp.Regexp
}{
	{name: "手机号", pattern: regexp.MustCompile(`(^|[^0-9])(?:\+?86[- ]?)?1[3-9][0-9]{9}([^0-9]|$)`)},
	{name: "邮箱", pattern: regexp.MustCompile(`(?i)[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}`)},
	{name: "身份证号", pattern: regexp.MustCompile(`(^|[^0-9])[0-9]{17}[0-9Xx]([^0-9]|$)`)},
	{name: "银行卡号", pattern: regexp.MustCompile(`(^|[^0-9])[0-9]{16,19}([^0-9]|$)`)},
	{name: "访问凭证", pattern: regexp.MustCompile(`(?i)(password|passwd|密码|token|secret|api[_ -]?key)[[:space:]]*[:：=][[:space:]]*[^[:space:]]{6,}`)},
}

// The manifest protects both embedded content and any explicitly configured
// external override against accidental changes.
var transcriptExpectations = map[string]transcriptExpectation{
	"course-02": {SHA256: "3ebc019bd27646635acf3a27e37f78ddafa833884ecee357665717708bd1c0c7", Segments: 3, FirstTimestamp: "00:00:00", LastTimestamp: "00:00:24"},
	"course-01": {SHA256: "b56a15693161fc6d73800e4ea834fae15cc056d68a220056ac837f826e1c2393", Segments: 3, FirstTimestamp: "00:00:00", LastTimestamp: "00:00:18"},
}

// The public samples contain transcripts only. Set both replay fields for recorded courses.
var catalog = []catalogEntry{
	{
		CourseSummary: CourseSummary{
			ID:    "course-02",
			Title: "示例课 · 核对商品文案",
			Date:  "2026.01.08",
		},
		transcriptFile: "course-02.txt",
	},
	{
		CourseSummary: CourseSummary{
			ID:    "course-01",
			Title: "示例课 · 整理商品资料",
			Date:  "2026.01.01",
		},
		transcriptFile: "course-01.txt",
	},
}

func ListCourses() []CourseSummary {
	courses := make([]CourseSummary, 0, len(catalog))
	for _, entry := range catalog {
		courses = append(courses, entry.CourseSummary)
	}
	return courses
}

func GetCourse(id string) (Course, error) {
	for _, entry := range catalog {
		if entry.ID != id {
			continue
		}
		expectation, ok := transcriptExpectations[id]
		if !ok {
			return Course{}, fmt.Errorf("课程 %s 缺少文字稿校验信息", id)
		}
		return loadCourse(entry, expectation)
	}
	return Course{}, ErrCourseNotFound
}

func ExportAllTranscriptsMarkdown() ([]byte, error) {
	return exportAllTranscriptsMarkdown(catalog, transcriptExpectations, loadCourse)
}

func exportAllTranscriptsMarkdown(
	entries []catalogEntry,
	expectations map[string]transcriptExpectation,
	loader func(catalogEntry, transcriptExpectation) (Course, error),
) ([]byte, error) {
	courses := make([]Course, 0, len(entries))
	for _, entry := range entries {
		expectation, ok := expectations[entry.ID]
		if !ok {
			return nil, fmt.Errorf("课程 %s 缺少文字稿校验信息", entry.ID)
		}
		course, err := loader(entry, expectation)
		if err != nil {
			return nil, fmt.Errorf("课程 %s 导出失败: %w", entry.ID, err)
		}
		courses = append(courses, course)
	}

	return renderCoursesMarkdown(courses), nil
}

func renderCoursesMarkdown(courses []Course) []byte {
	var output strings.Builder
	output.WriteString("# 培训中心课程文稿\n\n")
	for index, course := range courses {
		if index > 0 {
			output.WriteString("---\n\n")
		}
		fmt.Fprintf(&output, "## %s %s\n\n", course.Date, course.Title)
		if course.ReplayURL != "" {
			fmt.Fprintf(&output, "[课程回放](%s)\n\n", course.ReplayURL)
			fmt.Fprintf(&output, "回放密码：%s\n\n", course.ReplayPassword)
		}
		for _, section := range course.Transcript {
			metadata := make([]string, 0, 2)
			if section.Timestamp != "" {
				metadata = append(metadata, section.Timestamp)
			}
			if section.Speaker != "" {
				metadata = append(metadata, section.Speaker)
			}
			if len(metadata) > 0 {
				fmt.Fprintf(&output, "**%s**\n\n", strings.Join(metadata, " · "))
			}
			output.WriteString(section.Content)
			output.WriteString("\n\n")
		}
	}
	return []byte(output.String())
}

func ValidateAllContent() error {
	for _, entry := range catalog {
		expectation, ok := transcriptExpectations[entry.ID]
		if !ok {
			return fmt.Errorf("课程 %s 缺少文字稿校验信息", entry.ID)
		}
		if _, err := loadCourse(entry, expectation); err != nil {
			return fmt.Errorf("课程 %s 校验失败: %w", entry.ID, err)
		}
	}
	return nil
}

// ValidateStorageIsolation prevents an optional external transcript directory
// from overlapping Nuwa's unauthenticated static-file tree. Embedded content
// does not have a filesystem path and is therefore isolated by construction.
func ValidateStorageIsolation(publicStorePath string) error {
	if strings.TrimSpace(os.Getenv(transcriptStorageEnv)) == "" {
		return nil
	}
	publicStorePath = strings.TrimSpace(publicStorePath)
	if publicStorePath == "" {
		return errors.New("公开文件目录未配置，无法确认培训资料隔离")
	}
	privateRoot, err := transcriptStorageRoot()
	if err != nil {
		return err
	}
	publicRoot, err := canonicalPath(publicStorePath)
	if err != nil {
		return fmt.Errorf("解析公开文件目录失败: %w", err)
	}
	if pathContains(privateRoot, publicRoot) || pathContains(publicRoot, privateRoot) {
		return fmt.Errorf("培训资料目录与公开文件目录重叠")
	}
	return nil
}

func loadCourse(entry catalogEntry, expectation transcriptExpectation) (Course, error) {
	if entry.ReplayURL != "" || entry.replayPassword != "" {
		if strings.TrimSpace(entry.ReplayURL) == "" {
			return Course{}, fmt.Errorf("课程 %s 缺少回放链接", entry.ID)
		}
		if err := validateReplayPassword(entry.ID, entry.replayPassword); err != nil {
			return Course{}, err
		}
	}
	source, err := readPrivateTranscript(entry.transcriptFile)
	if err != nil {
		return Course{}, fmt.Errorf("读取课程文字稿 %s: %w", entry.ID, err)
	}
	checksum := sha256.Sum256(source)
	if fmt.Sprintf("%x", checksum) != expectation.SHA256 {
		return Course{}, fmt.Errorf("课程 %s 的文字稿校验指纹不一致", entry.ID)
	}

	transcript, err := parseTranscript(entry.ID, string(source))
	if err != nil {
		return Course{}, err
	}
	if len(transcript) != expectation.Segments {
		return Course{}, fmt.Errorf(
			"课程 %s 的文字稿段数不一致: %d",
			entry.ID,
			len(transcript),
		)
	}
	if transcript[0].Timestamp != expectation.FirstTimestamp ||
		transcript[len(transcript)-1].Timestamp != expectation.LastTimestamp {
		return Course{}, fmt.Errorf("课程 %s 的文字稿首末时间点不一致", entry.ID)
	}
	return Course{
		CourseSummary:  entry.CourseSummary,
		ReplayPassword: entry.replayPassword,
		Transcript:     transcript,
	}, nil
}

func validateReplayPassword(courseID, password string) error {
	if password == "" || !replayPasswordPattern.MatchString(password) {
		return fmt.Errorf("课程 %s 的回放密码缺失或格式无效", courseID)
	}
	return nil
}

func readPrivateTranscript(fileName string) ([]byte, error) {
	if fileName == "" || filepath.Base(fileName) != fileName {
		return nil, errors.New("文字稿文件名无效")
	}
	if strings.TrimSpace(os.Getenv(transcriptStorageEnv)) == "" {
		source, err := embeddedTranscripts.ReadFile("content/" + fileName)
		if err != nil {
			return nil, fmt.Errorf("内置文字稿不可用: %w", err)
		}
		if len(source) == 0 || len(source) > maxTranscriptBytes {
			return nil, errors.New("内置文字稿文件大小无效")
		}
		return source, nil
	}

	root, err := transcriptStorageRoot()
	if err != nil {
		return nil, err
	}

	rootInfo, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("私有资料目录不可用: %w", err)
	}
	if !rootInfo.IsDir() {
		return nil, errors.New("私有资料路径不是目录")
	}
	if rootInfo.Mode().Perm()&0o077 != 0 {
		return nil, errors.New("私有资料目录权限过宽")
	}

	path := filepath.Join(root, fileName)
	info, err := os.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("私有文字稿不可用: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, errors.New("私有文字稿必须是普通文件")
	}
	if info.Mode().Perm()&0o077 != 0 {
		return nil, errors.New("私有文字稿文件权限过宽")
	}
	if info.Size() <= 0 || info.Size() > maxTranscriptBytes {
		return nil, errors.New("私有文字稿文件大小无效")
	}
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取私有文字稿失败: %w", err)
	}
	return source, nil
}

func transcriptStorageRoot() (string, error) {
	root := strings.TrimSpace(os.Getenv(transcriptStorageEnv))
	if root == "" {
		return "", errors.New("外部文字稿目录未配置")
	}
	return canonicalPath(root)
}

func canonicalPath(path string) (string, error) {
	abs, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err == nil {
		return resolved, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	return abs, nil
}

func pathContains(parent, child string) bool {
	relative, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	return relative == "." ||
		(relative != ".." && !strings.HasPrefix(relative, ".."+string(os.PathSeparator)))
}

func parseTranscript(courseID, source string) ([]TranscriptSection, error) {
	if err := validateTranscriptPrivacy(courseID, source); err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimPrefix(source, "\uFEFF"), "\n")
	sections := make([]TranscriptSection, 0, len(lines))

	for _, rawLine := range lines {
		line := strings.TrimSpace(strings.TrimSuffix(rawLine, "\r"))
		if line == "" {
			continue
		}
		matches := transcriptLinePattern.FindStringSubmatch(line)
		if len(matches) == 4 {
			sections = append(sections, TranscriptSection{
				ID:        fmt.Sprintf("%s-%03d", courseID, len(sections)+1),
				Speaker:   strings.TrimSpace(matches[1]),
				Timestamp: matches[2],
				Content:   strings.TrimSpace(matches[3]),
			})
			continue
		}
		if len(sections) == 0 {
			return nil, fmt.Errorf("课程 %s 的文字稿格式无效", courseID)
		}
		last := &sections[len(sections)-1]
		if last.Content == "" {
			last.Content = line
		} else {
			last.Content += " " + line
		}
	}

	if len(sections) == 0 {
		return nil, fmt.Errorf("课程 %s 的文字稿为空", courseID)
	}
	return sections, nil
}

func validateTranscriptPrivacy(courseID, source string) error {
	for _, check := range transcriptPrivacyPatterns {
		if check.pattern.MatchString(source) {
			return fmt.Errorf("课程 %s 的文字稿包含未脱敏的%s", courseID, check.name)
		}
	}
	return nil
}
