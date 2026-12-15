package initialize_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
)

const pluginImportPath = "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence"

// TestPluginIsRegistered prevents the customer-intelligence source from being
// merged while the Nuwa plugin registry silently omits it. That state compiles,
// but every production API returns 404 and the menu falls back to a placeholder.
func TestPluginIsRegistered(t *testing.T) {
	t.Helper()
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve registration guard source path")
	}
	registryPath := filepath.Join(filepath.Dir(currentFile), "..", "..", "..", "initialize", "plugin_biz_v2.go")
	file, err := parser.ParseFile(token.NewFileSet(), registryPath, nil, 0)
	if err != nil {
		t.Fatalf("parse Nuwa plugin registry: %v", err)
	}

	importFound := false
	for _, spec := range file.Imports {
		path, unquoteErr := strconv.Unquote(spec.Path.Value)
		if unquoteErr == nil && path == pluginImportPath {
			importFound = true
			break
		}
	}
	if !importFound {
		t.Fatalf("Nuwa plugin registry does not import %q", pluginImportPath)
	}

	registryEntryFound := false
	ast.Inspect(file, func(node ast.Node) bool {
		literal, ok := node.(*ast.CompositeLit)
		if !ok || len(literal.Elts) != 2 {
			return true
		}
		key, ok := literal.Elts[0].(*ast.BasicLit)
		if !ok || key.Kind != token.STRING {
			return true
		}
		keyValue, unquoteErr := strconv.Unquote(key.Value)
		if unquoteErr != nil || keyValue != "customer_intelligence" {
			return true
		}
		selector, ok := literal.Elts[1].(*ast.SelectorExpr)
		if !ok || selector.Sel.Name != "Plugin" {
			return true
		}
		packageName, ok := selector.X.(*ast.Ident)
		registryEntryFound = ok && packageName.Name == "customer_intelligence"
		return !registryEntryFound
	})
	if !registryEntryFound {
		t.Fatal("Nuwa plugin registry is missing customer_intelligence.Plugin")
	}
}
