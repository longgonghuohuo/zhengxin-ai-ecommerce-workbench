package request

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
)

type SysAutoCodePackageCreate struct {
	Desc           string `json:"desc" example:"描述"`
	Label          string `json:"label" example:"展示名"`
	Template       string `json:"template"  example:"模版"`
	PackageName    string `json:"packageName" example:"包名"`
	Module         string `json:"-" example:"模块"`
	GenerateWeb    bool   `json:"generateWeb" example:"true"`    // 是否生成前端代码
	GenerateServer bool   `json:"generateServer" example:"true"` // 是否生成后端代码
}

func (r *SysAutoCodePackageCreate) AutoCode() AutoCode {
	return AutoCode{
		Package:        r.PackageName,
		PackageName:    r.PackageName,
		Module:         global.GVA_CONFIG.AutoCode.Module,
		GenerateWeb:    r.GenerateWeb,
		GenerateServer: r.GenerateServer,
	}
}

func (r *SysAutoCodePackageCreate) Create() model.SysAutoCodePackage {
	return model.SysAutoCodePackage{
		Desc:        r.Desc,
		Label:       r.Label,
		Template:    r.Template,
		PackageName: r.PackageName,
		Module:      global.GVA_CONFIG.AutoCode.Module,
	}
}
