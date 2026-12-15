package api

import (
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	req "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_showcase/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_showcase/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type ShowcaseAPI struct{}

func fail(c *gin.Context, err error) {
	global.GVA_LOG.Warn("效果案例请求失败", zap.Error(err), zap.Uint("userId", utils.GetUserID(c)), zap.Uint("orgId", utils.GetOrgId(c)), zap.String("path", c.FullPath()))
	response.FailWithMessage(err.Error(), c)
}

// GetShowcaseList 读取某插件的效果案例
// @Tags 效果案例库
// @Summary 读取指定插件的前后对比案例（跨组织可见）
// @Security ApiKeyAuth
// @Produce application/json
// @Param pluginKey query string true "插件标识"
// @Param includeHidden query bool false "是否含隐藏项(仅超管生效)"
// @Success 200 {object} response.Response{data=[]model.Showcase} "案例列表"
// @Router /visualShowcase/getShowcaseList [get]
func (a *ShowcaseAPI) GetShowcaseList(c *gin.Context) {
	var r req.ListRequest
	if err := c.ShouldBindQuery(&r); err != nil {
		fail(c, err)
		return
	}
	// 隐藏案例只对超管可见：隐藏的标题/素材归属不该泄露给普通角色。
	if utils.GetUserAuthorityId(c) != 888 {
		r.IncludeHidden = false
	}
	list, err := showcaseService.List(c.Request.Context(), r)
	if err != nil {
		fail(c, err)
		return
	}
	response.OkWithData(list, c)
}

// GetShowcaseAsset 读取案例的前图或后图
// @Tags 效果案例库
// @Summary 读取可见案例的前图 / 后图
// @Security ApiKeyAuth
// @Produce image/png
// @Param id query uint true "案例ID"
// @Param side query string true "before | after"
// @Success 200 {file} binary "图片"
// @Router /visualShowcase/getShowcaseAsset [get]
func (a *ShowcaseAPI) GetShowcaseAsset(c *gin.Context) {
	var r req.AssetRequest
	if err := c.ShouldBindQuery(&r); err != nil {
		fail(c, err)
		return
	}
	d, err := showcaseService.GetAsset(c.Request.Context(), r.ID, r.Side)
	if err != nil {
		fail(c, err)
		return
	}
	c.Header("Cache-Control", "private, max-age=600")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": d.Filename}))
	c.Data(http.StatusOK, d.MIMEType, d.Content)
}

// CreateShowcase 直接登记一条效果案例
// @Tags 效果案例库
// @Summary 用已有素材登记一条前后对比案例（场景插件一般走各自的 publishShowcase）
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateShowcaseRequest true "案例信息"
// @Success 200 {object} response.Response{data=model.Showcase} "案例"
// @Router /visualShowcase/createShowcase [post]
func (a *ShowcaseAPI) CreateShowcase(c *gin.Context) {
	var r req.CreateShowcaseRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		fail(c, err)
		return
	}
	// 素材组织固定为调用者所在组织：不允许用别的组织的素材 ID 建全局案例。
	item, err := showcaseService.Create(c.Request.Context(), service.CreateInput{
		PluginKey: r.PluginKey, Title: r.Title, Category: r.Category,
		BeforeAssetID: r.BeforeAssetID, AfterAssetID: r.AfterAssetID, AssetOrgID: utils.GetOrgId(c),
		SourceTaskID: r.SourceTaskID, CreatedBy: utils.GetUserID(c), Sort: r.Sort,
	})
	if err != nil {
		fail(c, err)
		return
	}
	response.OkWithData(item, c)
}

// UpdateShowcase 更新案例标题 / 分组 / 排序 / 可见性
// @Tags 效果案例库
// @Summary 更新案例
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.UpdateShowcaseRequest true "更新字段"
// @Success 200 {object} response.Response{data=model.Showcase} "案例"
// @Router /visualShowcase/updateShowcase [post]
func (a *ShowcaseAPI) UpdateShowcase(c *gin.Context) {
	var r req.UpdateShowcaseRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		fail(c, err)
		return
	}
	item, err := showcaseService.Update(c.Request.Context(), r)
	if err != nil {
		fail(c, err)
		return
	}
	response.OkWithData(item, c)
}

// DeleteShowcase 删除案例
// @Tags 效果案例库
// @Summary 删除案例（软删）
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.IDRequest true "案例ID"
// @Success 200 {object} response.Response "删除成功"
// @Router /visualShowcase/deleteShowcase [post]
func (a *ShowcaseAPI) DeleteShowcase(c *gin.Context) {
	var r req.IDRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		fail(c, err)
		return
	}
	if err := showcaseService.Delete(c.Request.Context(), r.ID); err != nil {
		fail(c, err)
		return
	}
	response.OkWithMessage("删除成功", c)
}
