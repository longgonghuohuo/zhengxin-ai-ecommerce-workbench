package request

// WXLoginRequest 微信登录请求
type WXLoginRequest struct {
	Code string `json:"code" binding:"required"` // 微信授权码
}

// WXBindRequest 微信绑定请求
type WXBindRequest struct {
	UserId uint   `json:"userId" binding:"required"` // 要绑定的用户ID
	Code   string `json:"code" binding:"required"`   // 微信授权码
}

// WXRegisterRequest 微信注册请求
type WXRegisterRequest struct {
	Username string `json:"username" binding:"required"` // 用户名
	Password string `json:"password" binding:"required"` // 密码
	NickName string `json:"nickName"`                    // 昵称
	Code     string `json:"code" binding:"required"`     // 微信授权码
}
