package main

//go:generate go mod tidy
//go:generate go mod download
//go:generate go run gen.go

import (
	"gorm.io/gen"
	"path/filepath"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
)

func main() {
	g := gen.NewGenerator(gen.Config{OutPath: filepath.Join("..", "..", "..", "organizational", "blender", "model", "dao"), Mode: gen.WithoutContext | gen.WithDefaultQuery | gen.WithQueryInterface})
	g.ApplyBasic(
		new(model.Organizational),
	)
	g.Execute()
}
