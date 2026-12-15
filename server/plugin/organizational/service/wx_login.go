package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	orgUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/utils"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"gorm.io/gorm"
)

var WxLoginService = new(wxLoginService)

type wxLoginService struct{}

// 微信登录相关常量
const (
	SCAN        = "SCAN"
	UNSUBSCRIBE = "unsubscribe"
	SUBSCRIBE   = "subscribe"
)

// 登录码信息
type CodeInfo struct {
	CanLogin   bool
	OpenId     string
	CreateTime int64
}

// 全局登录码映射（实际项目中建议使用Redis）
var LoginCodeMap = make(map[string]CodeInfo)

// CheckSignature 验证微信签名
func (s *wxLoginService) CheckSignature(signature, timestamp, nonce, token string) error {
	ok := orgUtils.CheckSignature(signature, timestamp, nonce, token)
	if ok {
		return nil
	} else {
		return errors.New("校验失败")
	}
}

// HandleWXMessage 处理微信消息
func (s *wxLoginService) HandleWXMessage(textMsg model.WXTextMsg, openid string) (msg []byte, err error) {
	switch textMsg.Event {
	case SCAN:
		fmt.Println("用户扫码", textMsg.EventKey)
		LoginCodeMap[textMsg.EventKey] = CodeInfo{
			CanLogin:   true,
			OpenId:     openid,
			CreateTime: time.Now().Unix(),
		}
	case UNSUBSCRIBE:
		fmt.Println("用户取消关注")
	case SUBSCRIBE:
		if strings.Index(textMsg.EventKey, "_") > -1 {
			arg := strings.Split(textMsg.EventKey, "_")
			if arg[0] == "qrscene" {
				LoginCodeMap[arg[1]] = CodeInfo{
					CanLogin:   true,
					OpenId:     openid,
					CreateTime: time.Now().Unix(),
				}
			}
		}
	}
	return msg, err
}

// LoginOrBind 微信登录或绑定
func (s *wxLoginService) LoginOrBind(ctx context.Context, user model.WXUserInfo, userID uint) (*system.SysUser, error) {
	if userID != 0 {
		// 绑定逻辑
		err := global.GVA_DB.First(&model.WXUserInfo{}, "openid = ?", user.Openid).Error
		if err == nil {
			return nil, errors.New("此微信已绑定其他账号")
		}
		user.UserId = userID
		err = global.GVA_DB.Create(user).Error
		if err != nil {
			return nil, errors.New("此账号已绑定其他微信")
		}
		return nil, nil
	} else {
		// 扫码登录
		var loginUser model.WXUserInfo
		err := global.GVA_DB.First(&loginUser, "openid = ?", user.Openid).Error
		if err != nil {
			return nil, err
		}
		var resUser system.SysUser
		err = global.GVA_DB.First(&resUser, "id = ?", loginUser.UserId).Error
		if err != nil {
			return nil, err
		}
		return &resUser, nil
	}
}

// UnbindWX 解绑微信
func (s *wxLoginService) UnbindWX(ctx context.Context, userID uint) error {
	return global.GVA_DB.Delete(&model.WXUserInfo{}, "user_id = ?", userID).Error
}

// RegisterWithWX 微信注册
func (s *wxLoginService) RegisterWithWX(ctx context.Context, req request.WXRegisterRequest, wxUser model.WXUserInfo) (*system.SysUser, error) {
	var regUser system.SysUser
	err := global.GVA_DB.First(&regUser, "username = ?", req.Username).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 注册新用户
			hashedPassword := utils.BcryptHash(req.Password)
			newUser := system.SysUser{
				Username:    req.Username,
				Password:    hashedPassword,
				NickName:    req.NickName,
				AuthorityId: 9997, // 默认为客户端普通用户角色
				Enable:      1,
			}

			err = global.GVA_DB.Create(&newUser).Error
			if err != nil {
				return nil, err
			}

			// 绑定微信
			wxUser.UserId = newUser.ID
			err = global.GVA_DB.Create(wxUser).Error
			if err != nil {
				return nil, err
			}
			return &newUser, nil
		}
		return nil, err
	} else {
		// 用户已存在，验证密码
		if ok := utils.BcryptCheck(req.Password, regUser.Password); !ok {
			return nil, errors.New("密码错误")
		}

		// 绑定微信
		wxUser.UserId = regUser.ID
		err = global.GVA_DB.Create(wxUser).Error
		if err != nil {
			return nil, err
		}
	}
	return &regUser, nil
}

// GetWXUserInfo 获取微信用户信息
func (s *wxLoginService) GetWXUserInfo(ctx context.Context, userID uint) (*model.WXUserInfo, error) {
	var wxUser model.WXUserInfo
	err := global.GVA_DB.Where("user_id = ?", userID).First(&wxUser).Error
	if err != nil {
		return nil, err
	}
	return &wxUser, nil
}

// GetWXUserByOpenID 根据OpenID获取微信用户信息
func (s *wxLoginService) GetWXUserByOpenID(ctx context.Context, openID string) (*model.WXUserInfo, error) {
	var wxUser model.WXUserInfo
	err := global.GVA_DB.Where("openid = ?", openID).First(&wxUser).Error
	if err != nil {
		return nil, err
	}
	return &wxUser, nil
}

// IsWXBound 检查用户是否已绑定微信
func (s *wxLoginService) IsWXBound(ctx context.Context, userID uint) bool {
	var count int64
	global.GVA_DB.Model(&model.WXUserInfo{}).Where("user_id = ?", userID).Count(&count)
	return count > 0
}

// GetAccessToken 获取微信访问令牌
func (s *wxLoginService) GetAccessToken(ctx context.Context) (*model.AccessTokenRes, error) {
	// 这里需要实现获取微信访问令牌的逻辑
	// 具体实现可以参考微信官方文档
	return nil, errors.New("未实现")
}

// CreateLoginQR 创建登录二维码
func (s *wxLoginService) CreateLoginQR(ctx context.Context) (*model.LoginPicRes, error) {
	// 这里需要实现创建微信登录二维码的逻辑
	// 具体实现可以参考微信官方文档
	return nil, errors.New("未实现")
}
