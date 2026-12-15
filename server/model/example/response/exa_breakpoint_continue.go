package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/example"

type FilePathResponse struct {
	FilePath string `json:"filePath"`
}

type FileResponse struct {
	File example.ExaFile `json:"file"`
}
