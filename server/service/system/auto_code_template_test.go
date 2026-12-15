package system

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
)

func TestAutoCodeTemplateGeneratePluginCode(t *testing.T) {
	root := prepareAutoCodeTempRoot(t)
	info := buildPluginAutoCode(t)
	entity := model.SysAutoCodePackage{
		PackageName: info.Package,
		Template:    "plugin",
	}

	code, templates, _, err := AutoCodeTemplate.generate(context.Background(), info, entity)
	if err != nil {
		t.Fatalf("生成插件模板失败: %v", err)
	}

	if len(code) == 0 {
		t.Fatal("插件模板未生成任何代码")
	}
	if len(templates) == 0 {
		t.Fatal("插件模板映射为空")
	}
	pagePath := filepath.Join(root, "web", "src", "plugins", info.Package, "pages", "StudentPage.tsx")
	pageCode, ok := code[pagePath]
	if !ok {
		t.Fatalf("未找到插件页面代码: %s", pagePath)
	}
	if pageCode.Len() == 0 {
		t.Fatalf("插件页面代码为空: %s", pagePath)
	}

	assertFileContainsInString(t, pageCode.String(), "@/plugins/my_class/api")
	assertNoVueArtifactsInString(t, pageCode.String())
}

func TestAutoCodeTemplateGeneratePackageCode(t *testing.T) {
	root := prepareAutoCodeTempRoot(t)
	info := buildPackageAutoCode(t)
	entity := model.SysAutoCodePackage{
		PackageName: info.Package,
		Template:    "package",
	}

	code, templates, _, err := AutoCodeTemplate.generate(context.Background(), info, entity)
	if err != nil {
		t.Fatalf("生成功能包模板失败: %v", err)
	}

	if len(code) == 0 {
		t.Fatal("功能包模板未生成任何代码")
	}
	if len(templates) == 0 {
		t.Fatal("功能包模板映射为空")
	}
	pagePath := filepath.Join(root, "web", "src", "features", info.Package, "pages", "UserPage.tsx")
	pageCode, ok := code[pagePath]
	if !ok {
		t.Fatalf("未找到功能包页面代码: %s", pagePath)
	}
	if pageCode.Len() == 0 {
		t.Fatalf("功能包页面代码为空: %s", pagePath)
	}

	assertFileContainsInString(t, pageCode.String(), "@/features/user_feature/api")
	assertNoVueArtifactsInString(t, pageCode.String())
}

func assertFileContainsInString(t *testing.T, content string, expected string) {
	t.Helper()

	if !strings.Contains(content, expected) {
		t.Fatalf("内容不包含期望片段 %q\n内容:\n%s", expected, content)
	}
}

func assertNoVueArtifactsInString(t *testing.T, content string) {
	t.Helper()

	if strings.Contains(content, ".vue") || strings.Contains(content, "@/views/") {
		t.Fatalf("内容仍包含 Vue 残留\n内容:\n%s", content)
	}
}
