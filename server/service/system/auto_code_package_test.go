package system

import (
	"context"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/template"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/autocode"
)

func TestCreatePluginDirectoryStructure(t *testing.T) {
	root := prepareAutoCodeTempRoot(t)
	service := &autoCodePackage{}

	if err := service.createPluginDirectoryStructure("test_plugin"); err != nil {
		t.Fatalf("创建插件目录结构失败: %v", err)
	}

	baseDir := filepath.Join(root, "web", "src", "plugins", "test_plugin")
	assertReactScaffold(t, baseDir)
}

func TestCreatePackageDirectoryStructure(t *testing.T) {
	root := prepareAutoCodeTempRoot(t)
	service := &autoCodePackage{}
	info := buildPackageAutoCode(t)

	if err := service.createPackageDirectoryStructure(info.Package, info); err != nil {
		t.Fatalf("创建功能包目录结构失败: %v", err)
	}

	baseDir := filepath.Join(root, "web", "src", "features", info.Package)
	assertReactScaffold(t, baseDir)
}

func TestPluginTemplatesWriteReactOutputs(t *testing.T) {
	root := prepareAutoCodeTempRoot(t)
	service := &autoCodePackage{}
	info := buildPluginAutoCode(t)

	if err := service.createPluginDirectoryStructure(info.Package); err != nil {
		t.Fatalf("创建插件目录结构失败: %v", err)
	}

	entity := model.SysAutoCodePackage{
		PackageName: info.Package,
		Template:    "plugin",
	}

	renderGeneratedOutputs(t, info, entity)

	if err := service.updateIndexFiles(info.Package, info.StructName, true); err != nil {
		t.Fatalf("更新插件 index 文件失败: %v", err)
	}
	if err := service.updateIndexFiles(info.Package, info.StructName, true); err != nil {
		t.Fatalf("重复更新插件 index 文件失败: %v", err)
	}

	baseDir := filepath.Join(root, "web", "src", "plugins", info.Package)
	assertGeneratedIndexes(t, baseDir, info.StructName)
	assertFileContains(t, filepath.Join(baseDir, "pages", "StudentPage.tsx"), "@/plugins/my_class/api")
	assertFileContains(t, filepath.Join(baseDir, "components", "StudentForm.tsx"), "@/plugins/my_class/types")
	assertNoVueArtifacts(t, filepath.Join(baseDir, "pages", "StudentPage.tsx"))
	assertNoVueArtifacts(t, filepath.Join(baseDir, "components", "StudentForm.tsx"))

	assertGoFileParses(t, filepath.Join(root, "server", "plugin", info.Package, "api", "student.go"))
	assertGoFileParses(t, filepath.Join(root, "server", "plugin", info.Package, "service", "student.go"))
	assertGoFileParses(t, filepath.Join(root, "server", "plugin", info.Package, "router", "student.go"))
	assertGoFileParses(t, filepath.Join(root, "server", "plugin", info.Package, "model", "student.go"))
	assertGoFileParses(t, filepath.Join(root, "server", "plugin", info.Package, "model", "request", "student.go"))
	assertGoFileParses(t, filepath.Join(root, "server", "plugin", info.Package, "gen", "gen.go"))
}

func TestPackageTemplatesWriteReactOutputs(t *testing.T) {
	root := prepareAutoCodeTempRoot(t)
	service := &autoCodePackage{}
	info := buildPackageAutoCode(t)

	if err := service.createPackageDirectoryStructure(info.Package, info); err != nil {
		t.Fatalf("创建功能包目录结构失败: %v", err)
	}

	entity := model.SysAutoCodePackage{
		PackageName: info.Package,
		Template:    "package",
	}

	renderGeneratedOutputs(t, info, entity)

	if err := service.updateIndexFiles(info.Package, info.StructName, false); err != nil {
		t.Fatalf("更新功能包 index 文件失败: %v", err)
	}
	if err := service.updateIndexFiles(info.Package, info.StructName, false); err != nil {
		t.Fatalf("重复更新功能包 index 文件失败: %v", err)
	}

	baseDir := filepath.Join(root, "web", "src", "features", info.Package)
	assertGeneratedIndexes(t, baseDir, info.StructName)
	assertFileContains(t, filepath.Join(baseDir, "pages", "UserPage.tsx"), "@/features/user_feature/api")
	assertFileContains(t, filepath.Join(baseDir, "components", "UserForm.tsx"), "@/features/user_feature/types")
	assertNoVueArtifacts(t, filepath.Join(baseDir, "pages", "UserPage.tsx"))
	assertNoVueArtifacts(t, filepath.Join(baseDir, "components", "UserForm.tsx"))

	assertGoFileParses(t, filepath.Join(root, "server", "api", "v1", info.Package, "user.go"))
	assertGoFileParses(t, filepath.Join(root, "server", "service", info.Package, "user.go"))
	assertGoFileParses(t, filepath.Join(root, "server", "router", info.Package, "user.go"))
	assertGoFileParses(t, filepath.Join(root, "server", "model", info.Package, "user.go"))
}

func prepareAutoCodeTempRoot(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	projectRoot := globalRootForTest(t)

	copyDirForTest(t, filepath.Join(projectRoot, "server", "resource"), filepath.Join(root, "server", "resource"))
	baseFiles := []string{
		filepath.Join("server", "initialize", "plugin_biz_v2.go"),
		filepath.Join("server", "initialize", "router_biz.go"),
		filepath.Join("server", "initialize", "gorm_biz.go"),
		filepath.Join("server", "api", "v1", "enter.go"),
		filepath.Join("server", "service", "enter.go"),
		filepath.Join("server", "router", "enter.go"),
	}
	for _, relativePath := range baseFiles {
		copyFileForTest(t, filepath.Join(projectRoot, relativePath), filepath.Join(root, relativePath))
	}

	if err := os.MkdirAll(filepath.Join(root, "web", "src"), os.ModePerm); err != nil {
		t.Fatalf("创建 web 目录失败: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "server"), os.ModePerm); err != nil {
		t.Fatalf("创建 server 目录失败: %v", err)
	}

	originalConfig := global.GVA_CONFIG
	t.Cleanup(func() {
		global.GVA_CONFIG = originalConfig
	})

	global.GVA_CONFIG.AutoCode.Root = root
	global.GVA_CONFIG.AutoCode.Web = "web/src"
	global.GVA_CONFIG.AutoCode.Server = "server"
	global.GVA_CONFIG.AutoCode.Module = "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server"

	return root
}

func buildPluginAutoCode(t *testing.T) request.AutoCode {
	t.Helper()

	info := request.AutoCode{
		Package:             "my_class",
		PackageName:         "student",
		StructName:          "Student",
		TableName:           "students",
		Description:         "学生信息",
		Abbreviation:        "student",
		HumpPackageName:     "student",
		GvaModel:            true,
		GenerateWeb:         true,
		GenerateServer:      true,
		AutoCreateApiToSql:  false,
		AutoCreateMenuToSql: false,
		Fields: []*request.AutoCodeField{
			{
				FieldName:  "Name",
				FieldDesc:  "学生名字",
				FieldType:  "string",
				FieldJson:  "name",
				ColumnName: "name",
				Form:       true,
				Table:      true,
				Desc:       true,
			},
			{
				FieldName:       "Age",
				FieldDesc:       "年龄",
				FieldType:       "int",
				FieldJson:       "age",
				ColumnName:      "age",
				Form:            true,
				Table:           true,
				Desc:            true,
				FieldSearchType: "=",
			},
		},
	}

	if err := info.Pretreatment(); err != nil {
		t.Fatalf("预处理插件 AutoCode 失败: %v", err)
	}

	return info
}

func buildPackageAutoCode(t *testing.T) request.AutoCode {
	t.Helper()

	info := request.AutoCode{
		Package:             "user_feature",
		PackageName:         "user",
		StructName:          "User",
		TableName:           "users",
		Description:         "用户信息",
		Abbreviation:        "user",
		HumpPackageName:     "user",
		GvaModel:            true,
		GenerateWeb:         true,
		GenerateServer:      true,
		AutoCreateApiToSql:  false,
		AutoCreateMenuToSql: false,
		Fields: []*request.AutoCodeField{
			{
				FieldName:       "Username",
				FieldDesc:       "用户名",
				FieldType:       "string",
				FieldJson:       "username",
				ColumnName:      "username",
				Form:            true,
				Table:           true,
				Desc:            true,
				FieldSearchType: "LIKE",
			},
			{
				FieldName:  "Email",
				FieldDesc:  "邮箱",
				FieldType:  "string",
				FieldJson:  "email",
				ColumnName: "email",
				Form:       true,
				Table:      true,
				Desc:       true,
			},
		},
	}

	if err := info.Pretreatment(); err != nil {
		t.Fatalf("预处理功能包 AutoCode 失败: %v", err)
	}

	return info
}

func renderGeneratedOutputs(t *testing.T, info request.AutoCode, entity model.SysAutoCodePackage) {
	t.Helper()

	service := &autoCodePackage{}
	code, _, creates, err := service.templates(context.Background(), entity, info, false)
	if err != nil {
		t.Fatalf("获取模板映射失败: %v", err)
	}

	renderTemplateTargets(t, code, info)
	renderTemplateTargets(t, creates, info)
}

func renderTemplateTargets(t *testing.T, mappings map[string]string, info request.AutoCode) {
	t.Helper()

	for templatePath, outputPath := range mappings {
		files, err := template.New(filepath.Base(templatePath)).
			Funcs(autocode.GetTemplateFuncMap()).
			ParseFiles(templatePath)
		if err != nil {
			t.Fatalf("读取模板失败 %s: %v", templatePath, err)
		}

		if err := os.MkdirAll(filepath.Dir(outputPath), os.ModePerm); err != nil {
			t.Fatalf("创建目标目录失败 %s: %v", outputPath, err)
		}

		file, err := os.Create(outputPath)
		if err != nil {
			t.Fatalf("创建目标文件失败 %s: %v", outputPath, err)
		}

		err = files.Execute(file, info)
		closeErr := file.Close()
		if err != nil {
			t.Fatalf("渲染模板失败 %s: %v", outputPath, err)
		}
		if closeErr != nil {
			t.Fatalf("关闭目标文件失败 %s: %v", outputPath, closeErr)
		}
	}
}

func copyDirForTest(t *testing.T, src string, dst string) {
	t.Helper()

	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatalf("读取目录失败 %s: %v", src, err)
	}

	if err := os.MkdirAll(dst, os.ModePerm); err != nil {
		t.Fatalf("创建目录失败 %s: %v", dst, err)
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			copyDirForTest(t, srcPath, dstPath)
			continue
		}

		content, err := os.ReadFile(srcPath)
		if err != nil {
			t.Fatalf("读取文件失败 %s: %v", srcPath, err)
		}

		if err := os.WriteFile(dstPath, content, 0644); err != nil {
			t.Fatalf("写入文件失败 %s: %v", dstPath, err)
		}
	}
}

func copyFileForTest(t *testing.T, src string, dst string) {
	t.Helper()

	content, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("读取文件失败 %s: %v", src, err)
	}

	if err := os.MkdirAll(filepath.Dir(dst), os.ModePerm); err != nil {
		t.Fatalf("创建目录失败 %s: %v", dst, err)
	}

	if err := os.WriteFile(dst, content, 0644); err != nil {
		t.Fatalf("写入文件失败 %s: %v", dst, err)
	}
}

func assertReactScaffold(t *testing.T, baseDir string) {
	t.Helper()

	expectedDirs := []string{"api", "types", "components", "pages"}
	for _, dir := range expectedDirs {
		assertFileExists(t, filepath.Join(baseDir, dir))
		assertFileExists(t, filepath.Join(baseDir, dir, "index.ts"))
	}

	rootIndexPath := filepath.Join(baseDir, "index.ts")
	assertFileExists(t, rootIndexPath)
	assertFileContains(t, rootIndexPath, "export * from './api';")
	assertFileContains(t, rootIndexPath, "export * from './types';")
	assertFileContains(t, rootIndexPath, "export * from './components';")
	assertFileContains(t, rootIndexPath, "export * from './pages';")
}

func assertGeneratedIndexes(t *testing.T, baseDir string, structName string) {
	t.Helper()

	assertReactScaffold(t, baseDir)
	assertSingleExport(t, filepath.Join(baseDir, "api", "index.ts"), "export * from './"+strings.ToLower(structName)+"'")
	assertSingleExport(t, filepath.Join(baseDir, "types", "index.ts"), "export * from './"+strings.ToLower(structName)+"'")
	assertSingleExport(t, filepath.Join(baseDir, "components", "index.ts"), "export * from './"+structName+"Form'")
	assertSingleExport(t, filepath.Join(baseDir, "pages", "index.ts"), "export * from './"+structName+"Page'")
}

func assertSingleExport(t *testing.T, path string, expected string) {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取文件失败 %s: %v", path, err)
	}

	contentStr := string(content)
	if count := strings.Count(contentStr, expected); count != 1 {
		t.Fatalf("文件 %s 中导出 %q 的数量错误: %d\n内容:\n%s", path, expected, count, contentStr)
	}
}

func assertFileExists(t *testing.T, path string) {
	t.Helper()

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("期望路径存在但未找到 %s: %v", path, err)
	}
}

func assertGoFileParses(t *testing.T, path string) {
	t.Helper()

	assertFileExists(t, path)

	if _, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments); err != nil {
		t.Fatalf("生成的 Go 文件无法解析 %s: %v", path, err)
	}
}

func assertFileContains(t *testing.T, path string, expected string) {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取文件失败 %s: %v", path, err)
	}

	if !strings.Contains(string(content), expected) {
		t.Fatalf("文件 %s 不包含期望内容 %q\n内容:\n%s", path, expected, string(content))
	}
}

func assertNoVueArtifacts(t *testing.T, path string) {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取文件失败 %s: %v", path, err)
	}

	contentStr := string(content)
	if strings.Contains(contentStr, ".vue") || strings.Contains(contentStr, "@/views/") {
		t.Fatalf("文件 %s 仍包含 Vue 残留\n内容:\n%s", path, contentStr)
	}
}
