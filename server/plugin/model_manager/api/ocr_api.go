package api

import (
	"encoding/base64"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/request"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type OcrApi struct{}

// RecognizeImage 图片识别(OCR)
// @Tags     模型管理-图片识别
// @Summary  图片识别：把图片里的文字/版面转成文本或 Markdown
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body     request.RecognizeImageRequest true "识别参数(imageUrl/imageBase64 二选一)"
// @Success  200  {object} response.Response{data=service.OcrOutcome} "识别成功"
// @Router   /MM/ocr/recognizeImage [post]
func (a *OcrApi) RecognizeImage(c *gin.Context) {
	var req request.RecognizeImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	opts := mmService.OcrOptions{Mode: req.Mode, Prompt: req.Prompt, ModelID: req.ModelId}
	// 按 token 计费：付费方 = 当前用户所属组织（免费模型/未配价则自动不扣）
	ctx := mmService.WithOCRBilling(c.Request.Context(), utils.GetOrgId(c), utils.GetUserID(c), "图片识别")

	var (
		out any
		err error
	)
	if b64 := strings.TrimSpace(req.ImageBase64); b64 != "" {
		mime := req.MimeType
		// 前端常直接把 data URI 整段塞过来，这里拆出 mime 与裸 base64
		if strings.HasPrefix(b64, "data:") {
			if idx := strings.Index(b64, ";base64,"); idx > 0 {
				mime = b64[len("data:"):idx]
				b64 = b64[idx+len(";base64,"):]
			}
		}
		raw, decErr := base64.StdEncoding.DecodeString(b64)
		if decErr != nil {
			response.FailWithMessage("图片 base64 解码失败: "+decErr.Error(), c)
			return
		}
		out, err = mmService.Service.OcrService.RecognizeBytes(ctx, raw, mime, opts)
	} else {
		out, err = mmService.Service.OcrService.RecognizeURL(ctx, req.ImageUrl, opts)
	}
	if err != nil {
		global.GVA_LOG.Error("图片识别失败", zap.String("mode", req.Mode), zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithData(out, c)
}
