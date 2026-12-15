package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	commonResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model/request"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
)

type MediaLibraryAPI struct{}

// UploadAssets 上传素材
// @Tags     素材库
// @Summary  批量上传图片素材(组织内按内容去重)
// @Security ApiKeyAuth
// @accept   multipart/form-data
// @Produce  application/json
// @Param    files formData file true "图片文件,可多选"
// @Param    collectionId formData uint false "素材集ID,选填"
// @Success  200 {object} response.Response{data=service.UploadResult} "上传结果"
// @Router   /mediaLibrary/uploadAssets [post]
func (a *MediaLibraryAPI) UploadAssets(c *gin.Context) {
	form, err := c.MultipartForm()
	if err != nil {
		commonResponse.FailWithMessage("解析上传表单失败: "+err.Error(), c)
		return
	}
	files := form.File["files"]
	if len(files) == 0 {
		commonResponse.FailWithMessage("未收到上传文件,请使用 files 字段", c)
		return
	}
	var collectionID *uint
	if raw := c.PostForm("collectionId"); raw != "" {
		value, err := strconv.ParseUint(raw, 10, 64)
		if err != nil || value == 0 {
			commonResponse.FailWithMessage("collectionId 无效", c)
			return
		}
		id := uint(value)
		collectionID = &id
	}
	companyID, sourceOrgID, ok := mediaTenant(c)
	if !ok {
		return
	}
	result, err := assetService.UploadAssetsWithSource(files, collectionID, utils.GetUserID(c), companyID, sourceOrgID)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(result, c)
}

// GetAssetList 获取素材列表
// @Tags     素材库
// @Summary  分页检索当前组织素材
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    data query request.AssetListSearch true "分页与筛选"
// @Success  200 {object} response.Response{data=response.PageResult} "素材列表"
// @Router   /mediaLibrary/getAssetList [get]
func (a *MediaLibraryAPI) GetAssetList(c *gin.Context) {
	var req modelRequest.AssetListSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, _, ok := mediaTenant(c)
	if !ok {
		return
	}
	list, total, err := assetService.GetAssetList(req, companyID)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	page, pageSize := normalizePage(req.Page, req.PageSize)
	commonResponse.OkWithData(commonResponse.PageResult{List: list, Total: total, Page: page, PageSize: pageSize}, c)
}

// PreviewAsset 预览素材
// @Tags     素材库
// @Summary  按素材ID流式输出当前组织的图片内容
// @Security ApiKeyAuth
// @Produce  image/*
// @Param    id query uint true "素材ID"
// @Success  200 {file} binary "图片内容"
// @Router   /mediaLibrary/previewAsset [get]
func (a *MediaLibraryAPI) PreviewAsset(c *gin.Context) {
	value, err := strconv.ParseUint(c.Query("id"), 10, 64)
	if err != nil || value == 0 {
		commonResponse.FailWithMessage("id 无效", c)
		return
	}
	companyID, _, ok := mediaTenant(c)
	if !ok {
		return
	}
	content, err := assetService.GetAssetPreview(uint(value), companyID)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, max-age=86400")
	c.Data(200, content.MIMEType, content.Content)
}

func mediaTenant(c *gin.Context) (uint, uint, bool) {
	sourceOrgID := utils.GetOrgId(c)
	userID := utils.GetUserID(c)
	if sourceOrgID == 0 || userID == 0 {
		commonResponse.FailWithMessage("用户或组织身份无效", c)
		return 0, 0, false
	}
	if utils.GetUserAuthorityId(c) != 888 && !orgService.Service.Organizational.IsNodeMember(sourceOrgID, userID) {
		commonResponse.FailWithMessage("当前用户不是登录组织成员", c)
		return 0, 0, false
	}
	companyID, err := orgService.Service.Organizational.ResolveCompanyID(sourceOrgID)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return 0, 0, false
	}
	return companyID, sourceOrgID, true
}

func normalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}
