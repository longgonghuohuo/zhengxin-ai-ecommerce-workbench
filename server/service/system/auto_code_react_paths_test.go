package system

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
)

func TestAutoCodeMenuUsesReactPaths(t *testing.T) {
	info := request.AutoCode{
		Package:    "demo",
		StructName: "Demo",
	}

	packageMenu := info.Menu("package")
	if packageMenu.Component != "features/demo/pages/DemoPage.tsx" {
		t.Fatalf("package 菜单路径错误: %s", packageMenu.Component)
	}

	pluginMenu := info.Menu("plugin")
	if pluginMenu.Component != "plugins/demo/pages/DemoPage.tsx" {
		t.Fatalf("plugin 菜单路径错误: %s", pluginMenu.Component)
	}
}

func TestReactPackageTemplatesUseFeatureImports(t *testing.T) {
	root := filepath.Join(globalRootForTest(t), "server", "resource", "package", "web")

	assertTemplateContains(t, filepath.Join(root, "pages", "page.tsx.tpl"), "@/features/{{.Package}}/api")
	assertTemplateContains(t, filepath.Join(root, "pages", "page.tsx.tpl"), "@/features/{{.Package}}/types")
	assertTemplateContains(t, filepath.Join(root, "components", "form.tsx.tpl"), "@/features/{{.Package}}/api")
	assertTemplateContains(t, filepath.Join(root, "components", "form.tsx.tpl"), "@/features/{{.Package}}/types")
}

func TestReactTemplateMappingUsesFeatureAndPluginDirs(t *testing.T) {
	projectRoot := globalRootForTest(t)

	t.Run("package", func(t *testing.T) {
		code := request.AutoCode{
			Package:         "feature_demo",
			PackageName:     "featureDemo",
			StructName:      "FeatureDemo",
			HumpPackageName: "featureDemo",
			Description:     "功能示例",
			Abbreviation:    "featureDemo",
			GvaModel:        true,
			GenerateWeb:     true,
			GenerateServer:  false,
			PrimaryField: &request.AutoCodeField{
				FieldJson: "ID",
				FieldType: "uint",
			},
		}

		entity := model.SysAutoCodePackage{
			PackageName: "feature_demo",
			Template:    "package",
		}

		originalRoot := global.GVA_CONFIG.AutoCode.Root
		originalWeb := global.GVA_CONFIG.AutoCode.Web
		originalServer := global.GVA_CONFIG.AutoCode.Server
		defer func() {
			global.GVA_CONFIG.AutoCode.Root = originalRoot
			global.GVA_CONFIG.AutoCode.Web = originalWeb
			global.GVA_CONFIG.AutoCode.Server = originalServer
		}()
		global.GVA_CONFIG.AutoCode.Root = projectRoot
		global.GVA_CONFIG.AutoCode.Web = "web/src"
		global.GVA_CONFIG.AutoCode.Server = "server"

		result, _, _, err := AutoCodePackage.templates(context.Background(), entity, code, false)
		if err != nil {
			t.Fatalf("package 模板映射失败: %v", err)
		}

		assertHasTargetPrefix(t, result, filepath.Join(projectRoot, "web", "src", "features", "feature_demo"))
	})

	t.Run("plugin", func(t *testing.T) {
		code := request.AutoCode{
			Package:         "plugin_demo",
			PackageName:     "pluginDemo",
			StructName:      "PluginDemo",
			HumpPackageName: "pluginDemo",
			Description:     "插件示例",
			Abbreviation:    "pluginDemo",
			GvaModel:        true,
			GenerateWeb:     true,
			GenerateServer:  false,
			PrimaryField: &request.AutoCodeField{
				FieldJson: "ID",
				FieldType: "uint",
			},
		}

		entity := model.SysAutoCodePackage{
			PackageName: "plugin_demo",
			Template:    "plugin",
		}

		originalRoot := global.GVA_CONFIG.AutoCode.Root
		originalWeb := global.GVA_CONFIG.AutoCode.Web
		originalServer := global.GVA_CONFIG.AutoCode.Server
		defer func() {
			global.GVA_CONFIG.AutoCode.Root = originalRoot
			global.GVA_CONFIG.AutoCode.Web = originalWeb
			global.GVA_CONFIG.AutoCode.Server = originalServer
		}()
		global.GVA_CONFIG.AutoCode.Root = projectRoot
		global.GVA_CONFIG.AutoCode.Web = "web/src"
		global.GVA_CONFIG.AutoCode.Server = "server"

		result, _, _, err := AutoCodePackage.templates(context.Background(), entity, code, false)
		if err != nil {
			t.Fatalf("plugin 模板映射失败: %v", err)
		}

		assertHasTargetPrefix(t, result, filepath.Join(projectRoot, "web", "src", "plugins", "plugin_demo"))
	})
}

func TestReactGenerateRendersExpectedWebContent(t *testing.T) {
	projectRoot := globalRootForTest(t)

	originalRoot := global.GVA_CONFIG.AutoCode.Root
	originalWeb := global.GVA_CONFIG.AutoCode.Web
	originalServer := global.GVA_CONFIG.AutoCode.Server
	originalModule := global.GVA_CONFIG.AutoCode.Module
	defer func() {
		global.GVA_CONFIG.AutoCode.Root = originalRoot
		global.GVA_CONFIG.AutoCode.Web = originalWeb
		global.GVA_CONFIG.AutoCode.Server = originalServer
		global.GVA_CONFIG.AutoCode.Module = originalModule
	}()
	global.GVA_CONFIG.AutoCode.Root = projectRoot
	global.GVA_CONFIG.AutoCode.Web = "web/src"
	global.GVA_CONFIG.AutoCode.Server = "server"
	global.GVA_CONFIG.AutoCode.Module = "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server"

	tests := []struct {
		name           string
		template       string
		packageName    string
		expectedDir    string
		expectedImport string
	}{
		{
			name:           "package",
			template:       "package",
			packageName:    "feature_demo",
			expectedDir:    "features",
			expectedImport: "@/features/feature_demo/api",
		},
		{
			name:           "plugin",
			template:       "plugin",
			packageName:    "plugin_demo",
			expectedDir:    "plugins",
			expectedImport: "@/plugins/plugin_demo/api",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code := request.AutoCode{
				Package:             tt.packageName,
				PackageName:         "demoRecord",
				StructName:          "DemoRecord",
				TableName:           "demo_records",
				Description:         "示例记录",
				Abbreviation:        "demoRecord",
				HumpPackageName:     "demoRecord",
				GvaModel:            true,
				GenerateWeb:         true,
				GenerateServer:      false,
				AutoCreateApiToSql:  false,
				AutoCreateMenuToSql: false,
				Fields: []*request.AutoCodeField{
					{
						FieldName:  "Name",
						FieldDesc:  "名称",
						FieldType:  "string",
						FieldJson:  "name",
						ColumnName: "name",
						Form:       true,
						Table:      true,
						Desc:       true,
					},
					{
						FieldName:       "ArrivalAt",
						FieldDesc:       "入园时间",
						FieldType:       "time.Time",
						FieldJson:       "arrivalAt",
						ColumnName:      "arrival_at",
						Form:            true,
						Table:           true,
						Desc:            true,
						FieldSearchType: "BETWEEN",
					},
				},
			}

			if err := code.Pretreatment(); err != nil {
				t.Fatalf("预处理失败: %v", err)
			}

			entity := model.SysAutoCodePackage{
				PackageName: tt.packageName,
				Template:    tt.template,
			}

			result, _, _, err := AutoCodeTemplate.generate(context.Background(), code, entity)
			if err != nil {
				t.Fatalf("渲染 React 模板失败: %v", err)
			}

			pageTarget := filepath.Join(projectRoot, "web", "src", tt.expectedDir, tt.packageName, "pages", "DemoRecordPage.tsx")
			formTarget := filepath.Join(projectRoot, "web", "src", tt.expectedDir, tt.packageName, "components", "DemoRecordForm.tsx")

			pageContent, ok := result[pageTarget]
			if !ok {
				t.Fatalf("未生成页面文件: %s", pageTarget)
			}
			if !strings.Contains(pageContent.String(), tt.expectedImport) {
				t.Fatalf("页面文件未使用预期 import: %s", tt.expectedImport)
			}
			if !strings.Contains(pageContent.String(), "<PageHeader") ||
				!strings.Contains(pageContent.String(), "搜索筛选") ||
				!strings.Contains(pageContent.String(), "数据列表") ||
				!strings.Contains(pageContent.String(), "const normalizeFormValues") ||
				!strings.Contains(pageContent.String(), "arrivalAt: data.arrivalAt ? new Date(data.arrivalAt) : undefined") {
				t.Fatalf("页面模板未生成新的搜索表格布局: %s", pageContent.String())
			}
			if strings.Contains(pageContent.String(), ".vue") || strings.Contains(pageContent.String(), "@/views/") {
				t.Fatalf("页面文件仍包含 Vue 残留: %s", pageContent.String())
			}

			formContent, ok := result[formTarget]
			if !ok {
				t.Fatalf("未生成表单文件: %s", formTarget)
			}
			if !strings.Contains(formContent.String(), tt.expectedImport) {
				t.Fatalf("表单文件未使用预期 import: %s", tt.expectedImport)
			}
			if !strings.Contains(formContent.String(), "const normalizeFormValues") ||
				!strings.Contains(formContent.String(), "arrivalAt: data.arrivalAt ? new Date(data.arrivalAt) : undefined") {
				t.Fatalf("表单文件未正确处理时间字段回填: %s", formContent.String())
			}
			if strings.Contains(formContent.String(), ".vue") || strings.Contains(formContent.String(), "@/views/") {
				t.Fatalf("表单文件仍包含 Vue 残留: %s", formContent.String())
			}
		})
	}
}

func TestUpdateIndexFilesUsesGeneratedReactFileNames(t *testing.T) {
	projectRoot := t.TempDir()
	baseDir := filepath.Join(projectRoot, "web", "src", "features", "demo_feature")
	for _, dir := range []string{"api", "types", "components", "pages"} {
		if err := os.MkdirAll(filepath.Join(baseDir, dir), 0755); err != nil {
			t.Fatalf("创建目录失败: %v", err)
		}
	}

	originalRoot := global.GVA_CONFIG.AutoCode.Root
	originalWeb := global.GVA_CONFIG.AutoCode.Web
	defer func() {
		global.GVA_CONFIG.AutoCode.Root = originalRoot
		global.GVA_CONFIG.AutoCode.Web = originalWeb
	}()
	global.GVA_CONFIG.AutoCode.Root = projectRoot
	global.GVA_CONFIG.AutoCode.Web = "web/src"

	if err := AutoCodePackage.updateIndexFiles("demo_feature", "DemoRecord", false); err != nil {
		t.Fatalf("更新 index 文件失败: %v", err)
	}

	assertTemplateContains(t, filepath.Join(baseDir, "api", "index.ts"), "export * from './demoRecord'")
	assertTemplateContains(t, filepath.Join(baseDir, "types", "index.ts"), "export * from './demoRecord'")
	assertTemplateContains(t, filepath.Join(baseDir, "components", "index.ts"), "export { default as DemoRecordForm } from './DemoRecordForm'")
	assertTemplateContains(t, filepath.Join(baseDir, "pages", "index.ts"), "export { default as DemoRecordPage } from './DemoRecordPage'")
}

func globalRootForTest(t *testing.T) string {
	t.Helper()

	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatalf("获取项目根目录失败: %v", err)
	}
	return root
}

func assertTemplateContains(t *testing.T, path string, expected string) {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取模板失败 %s: %v", path, err)
	}

	if !strings.Contains(string(content), expected) {
		t.Fatalf("模板 %s 不包含期望内容: %s", path, expected)
	}
}

func assertHasTargetPrefix(t *testing.T, targets map[string]string, prefix string) {
	t.Helper()

	for _, target := range targets {
		if strings.HasPrefix(target, prefix) {
			return
		}
	}

	t.Fatalf("未找到以 %s 开头的生成目标路径", prefix)
}
