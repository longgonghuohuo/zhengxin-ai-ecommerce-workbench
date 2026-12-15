package sandbox

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

func init() {
	if global.GVA_LOG == nil {
		global.GVA_LOG = zap.NewNop()
	}
}

func TestSlug(t *testing.T) {
	// ASCII 前缀 + 8 位哈希后缀
	if got := Slug("my-skill"); !strings.HasPrefix(got, "my-skill-") || len(got) != len("my-skill-")+8 {
		t.Errorf("Slug(my-skill)=%q 形态不对", got)
	}
	// 纯中文：ASCII 段空 → 仅 8 位哈希
	zh := Slug("复利计算器")
	if len(zh) != 8 {
		t.Errorf("纯中文 Slug 应为 8 位哈希，实际 %q", zh)
	}
	// 唯一性：不同中文名 → 不同目录(修复塌成同一 skill 目录的 bug)
	if Slug("复利计算器") == Slug("数据分析") {
		t.Errorf("不同技能名 slug 冲突了")
	}
	// 稳定性：同名两次一致
	if Slug("Weekly Report") != Slug("Weekly Report") {
		t.Errorf("Slug 不稳定")
	}
	// 非法字符被规整
	if strings.ContainsAny(Slug("a/b\\c"), "/\\") {
		t.Errorf("Slug 未清理路径分隔符")
	}
}

func TestCleanRelPath(t *testing.T) {
	ok := map[string]string{
		"scripts/a.py": "scripts/a.py",
		"./data/x.csv": "data/x.csv",
		"a/../b.txt":   "b.txt",
		"foo.py":       "foo.py",
	}
	for in, want := range ok {
		if got := CleanRelPath(in); got != want {
			t.Errorf("CleanRelPath(%q)=%q, want %q", in, got, want)
		}
	}
	bad := []string{"", "/etc/passwd", "../secret", "../../x", "  "}
	for _, in := range bad {
		if got := CleanRelPath(in); got != "" {
			t.Errorf("CleanRelPath(%q)=%q, want empty(rejected)", in, got)
		}
	}
}

func TestSkillDir(t *testing.T) {
	got := SkillDir("数据分析 report")
	if !strings.HasPrefix(got, "/home/gem/skills/report-") {
		t.Fatalf("SkillDir=%q, 应以 /home/gem/skills/report- 开头", got)
	}
}

// —— 整合测试：真实沙箱写技能文件 + 运行 ——

func itClient(t *testing.T) *Client {
	t.Helper()
	url := os.Getenv("SANDBOX_TEST_URL")
	keyFile := os.Getenv("SANDBOX_TEST_KEY")
	if url == "" || keyFile == "" {
		t.Skip("需 SANDBOX_TEST_URL + SANDBOX_TEST_KEY")
	}
	pem, err := os.ReadFile(keyFile)
	if err != nil {
		t.Fatal(err)
	}
	priv, err := jwt.ParseRSAPrivateKeyFromPEM(pem)
	if err != nil {
		t.Fatal(err)
	}
	return &Client{baseURL: strings.TrimRight(url, "/"), priv: priv, http: &http.Client{Timeout: 60 * time.Second}}
}

func TestIntegrationMaterializeAndRunScript(t *testing.T) {
	c := itClient(t)
	skill := "ut-skill-" + strconv.FormatInt(time.Now().Unix(), 36)
	files := []SkillFileInput{
		{Path: "scripts/greet.py", Content: "def greet(n):\n    return f'hi {n}'\n\nif __name__=='__main__':\n    print(greet('sandbox'))\n"},
		{Path: "data/nums.txt", Content: "10\n20\n30\n"},
		{Path: "../evil.py", Content: "SHOULD NOT BE WRITTEN"}, // 穿越路径应被丢弃
	}
	ready := c.MaterializeSkillFiles(context.Background(), skill, files)
	if len(ready) != 2 {
		t.Fatalf("期望 2 个合法文件就绪(穿越被丢)，实际 %d: %v", len(ready), ready)
	}
	dir := SkillDir(skill)

	// 1) shell 跑自带脚本
	res, err := c.Shell(context.Background(), "python "+dir+"/scripts/greet.py", "")
	if err != nil {
		t.Fatalf("运行脚本失败: %v", err)
	}
	if !strings.Contains(res.Data.Output, "hi sandbox") {
		t.Fatalf("脚本输出不对: %q", res.Data.Output)
	}

	// 2) code_interpreter 读自带数据文件求和
	jr, err := c.Jupyter(context.Background(), "print(sum(int(x) for x in open('"+dir+"/data/nums.txt')))", "ut-skill-sum")
	if err != nil {
		t.Fatalf("读数据文件失败: %v", err)
	}
	sum := ""
	for _, o := range jr.Data.Outputs {
		sum += o.Text
	}
	if !strings.Contains(sum, "60") {
		t.Fatalf("数据文件求和不对，期望 60，实际: %q", sum)
	}

	// 3) 穿越文件未落地(既不在 base 上级，也没写成)
	if _, err := c.ReadFile(context.Background(), "/home/gem/evil.py"); err == nil {
		t.Fatalf("穿越路径文件不应存在")
	}
}
