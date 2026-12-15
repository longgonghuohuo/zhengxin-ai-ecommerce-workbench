package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/example"

type ExaFileResponse struct {
	File example.ExaFileUploadAndDownload `json:"file"`
}
