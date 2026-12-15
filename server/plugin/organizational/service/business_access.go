package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	"go.uber.org/zap"
)

// RequireCompanyAPI checks live identity, saved company ownership and role policy.
// It never reads feature grants. createPath is selected by server-owned business code.
func RequireCompanyAPI(ctx context.Context, userID, sourceOrgID, expectedCompanyID uint, createPath string) (err error) {
	defer func() {
		if err == nil {
			return
		}
		fields := []zap.Field{zap.Error(err), zap.Uint("userID", userID), zap.Uint("sourceOrgID", sourceOrgID), zap.Uint("companyID", expectedCompanyID), zap.String("createPath", createPath)}
		if IsBusinessAccessDenied(err) {
			if global.GVA_LOG != nil {
				global.GVA_LOG.Warn("业务访问被拒绝", fields...)
			}
			return
		}
		if global.GVA_LOG != nil {
			global.GVA_LOG.Error("业务权限校验失败", fields...)
		}
		go func(cause string) {
			_, notifyErr := notify.Send(notify.SendInput{Title: "业务权限校验失败", Content: fmt.Sprintf("userID=%d sourceOrgID=%d companyID=%d path=%s error=%s", userID, sourceOrgID, expectedCompanyID, createPath, cause), Level: notify.LevelError, DedupKey: "business-access:check:" + createPath, DedupWindowSec: 600})
			if notifyErr != nil && global.GVA_LOG != nil {
				global.GVA_LOG.Error("发送业务权限故障通知失败", zap.Error(notifyErr), zap.Uint("userID", userID), zap.String("createPath", createPath))
			}
		}(err.Error())
	}()
	if expectedCompanyID == 0 {
		return businessDenied("任务公司身份无效")
	}
	if createPath == "" {
		return businessDenied("缺少业务接口")
	}
	if global.GVA_DB == nil {
		return fmt.Errorf("业务权限数据库未初始化")
	}
	db := global.GVA_DB.WithContext(ctx)
	actor, err := resolveBusinessActor(db, userID, sourceOrgID)
	if err != nil {
		return err
	}
	if actor.CompanyID != expectedCompanyID {
		return businessDenied("任务公司与来源组织的当前归属不一致")
	}
	return requireBusinessAPI(db, actor.AuthorityID, createPath)
}

var errBusinessAccessDenied = errors.New("业务访问被拒绝")

func businessDenied(reason string) error {
	return fmt.Errorf("%w: %s", errBusinessAccessDenied, reason)
}
func IsBusinessAccessDenied(err error) bool { return errors.Is(err, errBusinessAccessDenied) }
