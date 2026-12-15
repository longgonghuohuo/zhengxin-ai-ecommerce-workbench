package example

import (
	"context"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/example"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/example/request"
	exampleRes "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/example/response"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
	"github.com/qiniu/go-sdk/v7/storagev2/uptoken"
	"go.uber.org/zap"
)

type FileUploadAndDownloadApi struct{}

// UploadFile
//
//	@Tags		ExaFileUploadAndDownload
//	@Summary	上传文件示例
//	@Security	ApiKeyAuth
//	@accept		multipart/form-data
//	@Produce	application/json
//	@Param		file	formData	file															true	"上传文件示例"
//	@Success	200		{object}	response.Response{data=exampleRes.ExaFileResponse,msg=string}	"上传文件示例,返回包括文件详情"
//	@Router		/fileUploadAndDownload/upload [post]
func (b *FileUploadAndDownloadApi) UploadFile(c *gin.Context) {
	var file example.ExaFileUploadAndDownload
	noSave := c.DefaultQuery("noSave", "0")
	_, header, err := c.Request.FormFile("file")
	classId, _ := strconv.Atoi(c.DefaultPostForm("classId", "0"))
	// 从请求头获取路径前缀
	pathPrefix := c.GetHeader("path")
	if err != nil {
		global.GVA_LOG.Error("接收文件失败!", zap.Error(err))
		response.FailWithMessage("接收文件失败", c)
		return
	}
	if pathPrefix != "" {
		file, err = fileUploadAndDownloadService.UploadFile(header, noSave, classId, pathPrefix) // 传递路径前缀
	} else {
		file, err = fileUploadAndDownloadService.UploadFile(header, noSave, classId) // 不传递路径前缀
	}
	if err != nil {
		global.GVA_LOG.Error("上传文件失败!", zap.Error(err))
		response.FailWithMessage("上传文件失败", c)
		return
	}
	response.OkWithDetailed(exampleRes.ExaFileResponse{File: file}, "上传成功", c)
}

// EditFileName 编辑文件名或者备注
func (b *FileUploadAndDownloadApi) EditFileName(c *gin.Context) {
	var file example.ExaFileUploadAndDownload
	err := c.ShouldBindJSON(&file)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = fileUploadAndDownloadService.EditFileName(file)
	if err != nil {
		global.GVA_LOG.Error("编辑失败!", zap.Error(err))
		response.FailWithMessage("编辑失败", c)
		return
	}
	response.OkWithMessage("编辑成功", c)
}

// DeleteFile
//
//	@Tags		ExaFileUploadAndDownload
//	@Summary	删除文件
//	@Security	ApiKeyAuth
//	@Produce	application/json
//	@Param		data	body		example.ExaFileUploadAndDownload	true	"传入文件里面id即可"
//	@Success	200		{object}	response.Response{msg=string}		"删除文件"
//	@Router		/fileUploadAndDownload/deleteFile [post]
func (b *FileUploadAndDownloadApi) DeleteFile(c *gin.Context) {
	var file example.ExaFileUploadAndDownload
	err := c.ShouldBindJSON(&file)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := fileUploadAndDownloadService.DeleteFile(file); err != nil {
		global.GVA_LOG.Error("删除失败!", zap.Error(err))
		response.FailWithMessage("删除失败", c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// GetFileList
//
//	@Tags		ExaFileUploadAndDownload
//	@Summary	分页文件列表
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		request.ExaAttachmentCategorySearch						true	"页码, 每页大小, 分类id"
//	@Success	200		{object}	response.Response{data=response.PageResult,msg=string}	"分页文件列表,返回包括列表,总数,页码,每页数量"
//	@Router		/fileUploadAndDownload/getFileList [post]
func (b *FileUploadAndDownloadApi) GetFileList(c *gin.Context) {
	var pageInfo request.ExaAttachmentCategorySearch
	err := c.ShouldBindJSON(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := fileUploadAndDownloadService.GetFileRecordInfoList(pageInfo)
	if err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败", c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     pageInfo.Page,
		PageSize: pageInfo.PageSize,
	}, "获取成功", c)
}

// ImportURL
//
//	@Tags		ExaFileUploadAndDownload
//	@Summary	导入URL
//	@Security	ApiKeyAuth
//	@Produce	application/json
//	@Param		data	body		example.ExaFileUploadAndDownload	true	"对象"
//	@Success	200		{object}	response.Response{msg=string}		"导入URL"
//	@Router		/fileUploadAndDownload/importURL [post]
func (b *FileUploadAndDownloadApi) ImportURL(c *gin.Context) {
	var file []example.ExaFileUploadAndDownload
	err := c.ShouldBindJSON(&file)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := fileUploadAndDownloadService.ImportURL(&file); err != nil {
		global.GVA_LOG.Error("导入URL失败!", zap.Error(err))
		response.FailWithMessage("导入URL失败", c)
		return
	}
	response.OkWithMessage("导入URL成功", c)
}

// GetUploadToken 获取上传凭证
//
//	@Tags		FileUploadAndDownloadApi
//	@Summary	获取上传凭证
//	@Security	ApiKeyAuth
//	@Accept		application/json
//	@Produce	application/json
//	@Param		days	query		int		false	"文件过期天数（可选，设置后文件将在指定天数后自动删除）"
//	@Success	200	{object}	response.Response{data=object,msg=string}	"获取成功"
//	@Router		/fileUploadAndDownload/getUploadToken [get]
func (d *FileUploadAndDownloadApi) GetUploadToken(c *gin.Context) {
	// 检查七牛云配置是否完整
	if global.GVA_CONFIG.Qiniu.Bucket == "" {
		response.FailWithMessage("七牛云配置不完整：bucket 名称为空，请在系统设置中配置七牛云存储", c)
		return
	}

	if global.GVA_CONFIG.Qiniu.AccessKey == "" {
		response.FailWithMessage("七牛云配置不完整：AccessKey 为空，请在系统设置中配置七牛云存储", c)
		return
	}

	if global.GVA_CONFIG.Qiniu.SecretKey == "" {
		response.FailWithMessage("七牛云配置不完整：SecretKey 为空，请在系统设置中配置七牛云存储", c)
		return
	}

	if global.GVA_CONFIG.Qiniu.ImgPath == "" {
		response.FailWithMessage("七牛云配置不完整：CDN域名为空，请在系统设置中配置七牛云存储", c)
		return
	}

	// 获取可选的 days 参数
	daysStr := c.Query("days")
	var upToken string

	if daysStr != "" {
		// 有过期天数，使用 storage.PutPolicy 设置 DeleteAfterDays
		days, err := strconv.Atoi(daysStr)
		if err != nil || days <= 0 {
			response.FailWithMessage("days 参数必须是正整数", c)
			return
		}

		mac := qbox.NewMac(global.GVA_CONFIG.Qiniu.AccessKey, global.GVA_CONFIG.Qiniu.SecretKey)
		policy := storage.PutPolicy{
			Scope:           global.GVA_CONFIG.Qiniu.Bucket,
			DeleteAfterDays: days,
		}
		upToken = policy.UploadToken(mac)
	} else {
		// 无过期天数，使用原有逻辑（永久存储）
		mac := qbox.NewMac(global.GVA_CONFIG.Qiniu.AccessKey, global.GVA_CONFIG.Qiniu.SecretKey)
		putPolicy, err := uptoken.NewPutPolicy(global.GVA_CONFIG.Qiniu.Bucket, time.Now().Add(1*time.Hour))
		if err != nil {
			response.FailWithMessage("创建上传策略失败: "+err.Error(), c)
			return
		}

		upToken, err = uptoken.NewSigner(putPolicy, mac).GetUpToken(context.Background())
		if err != nil {
			response.FailWithMessage("生成上传凭证失败: "+err.Error(), c)
			return
		}
	}

	response.OkWithData(gin.H{
		"token":  upToken,
		"domain": global.GVA_CONFIG.Qiniu.ImgPath,
	}, c)
}
