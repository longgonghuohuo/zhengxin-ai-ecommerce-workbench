//go:generate go mod tidy
//go:generate go mod download
//go:generate go run gen.go
package main

import (
	"path/filepath"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"gorm.io/gen"
)

func main() {
	g := gen.NewGenerator(gen.Config{OutPath: filepath.Join("..", "..", "..", "model_manager", "blender", "model", "dao"), Mode: gen.WithoutContext | gen.WithDefaultQuery | gen.WithQueryInterface})
	g.ApplyBasic(
		new(model.ModelProvider),
		new(model.Model),
	)
	g.Execute()
}
