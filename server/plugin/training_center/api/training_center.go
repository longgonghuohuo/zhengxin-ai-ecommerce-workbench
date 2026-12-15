package api

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	commonresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	systemmodel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	organizationalservice "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	trainingservice "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/training_center/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type TrainingCenterAPI struct{}

func (a *TrainingCenterAPI) GetCourseList(c *gin.Context) {
	if !trainingCenterMember(c) {
		return
	}
	setPrivateResponseHeaders(c)
	commonresponse.OkWithData(trainingservice.ListCourses(), c)
}

func (a *TrainingCenterAPI) GetCourse(c *gin.Context) {
	if !trainingCenterMember(c) {
		return
	}
	id := strings.TrimSpace(c.Query("id"))
	if id == "" {
		commonresponse.FailWithMessage("课程 ID 不能为空", c)
		return
	}

	course, err := trainingservice.GetCourse(id)
	if errors.Is(err, trainingservice.ErrCourseNotFound) {
		c.JSON(http.StatusNotFound, commonresponse.Response{
			Code: commonresponse.ERROR,
			Data: map[string]any{},
			Msg:  err.Error(),
		})
		return
	}
	if err != nil {
		global.GVA_LOG.Error("培训中心课程读取失败", zap.String("courseID", id), zap.Error(err))
		commonresponse.FailWithMessage("课程文字稿暂时无法读取", c)
		return
	}

	setPrivateResponseHeaders(c)
	commonresponse.OkWithData(course, c)
}

func (a *TrainingCenterAPI) ExportAllTranscripts(c *gin.Context) {
	if !trainingCenterMember(c) {
		return
	}

	data, err := trainingservice.ExportAllTranscriptsMarkdown()
	if err != nil {
		global.GVA_LOG.Error("培训中心全部文稿导出失败", zap.Error(err))
		commonresponse.FailWithMessage("培训文稿暂时无法导出", c)
		return
	}

	setPrivateResponseHeaders(c)
	filename := "培训中心-全部课程文稿.md"
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(filename))
	c.Header("Content-Length", strconv.Itoa(len(data)))
	c.Data(http.StatusOK, "text/markdown; charset=utf-8", data)
}

func trainingCenterMember(c *gin.Context) bool {
	userID := utils.GetUserID(c)
	if userID == 0 {
		commonresponse.NoAuth("用户身份无效", c)
		return false
	}
	authorityID := utils.GetUserAuthorityId(c)
	if err := validateTrainingCenterAccount(userID, authorityID); err != nil {
		global.GVA_LOG.Warn(
			"培训中心账号状态校验失败",
			zap.Uint("userID", userID),
			zap.Uint("authorityID", authorityID),
			zap.Error(err),
		)
		commonresponse.NoAuth("账号状态已更新，请重新登录", c)
		return false
	}
	if authorityID == 888 {
		return true
	}
	orgID := utils.GetOrgId(c)
	if orgID == 0 || !organizationalservice.Service.Organizational.IsNodeMember(orgID, userID) {
		commonresponse.NoAuth("当前用户不是登录组织成员", c)
		return false
	}
	return true
}

func validateTrainingCenterAccount(userID, authorityID uint) error {
	if global.GVA_DB == nil {
		return errors.New("数据库未初始化")
	}
	var user systemmodel.SysUser
	if err := global.GVA_DB.Select("id", "enable", "authority_id").First(&user, userID).Error; err != nil {
		return errors.New("账号不存在或不可用")
	}
	if user.Enable != 1 {
		return errors.New("账号已冻结")
	}
	if user.AuthorityId != authorityID {
		return errors.New("账号角色已更新")
	}
	return nil
}

func setPrivateResponseHeaders(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
}
