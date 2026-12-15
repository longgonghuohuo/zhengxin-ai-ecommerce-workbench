package request

import (
	"encoding/json"
	"fmt"
	"go/token"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/pkg/errors"
)

type AutoCode struct {
	Package             string                 `json:"package"`
	PackageT            string                 `json:"-"`
	TableName           string                 `json:"tableName" example:"表名"`              // 表名
	BusinessDB          string                 `json:"businessDB" example:"业务数据库"`          // 业务数据库
	StructName          string                 `json:"structName" example:"Struct名称"`       // Struct名称
	PackageName         string                 `json:"packageName" example:"文件名称"`          // 文件名称
	Description         string                 `json:"description" example:"Struct中文名称"`    // Struct中文名称
	Abbreviation        string                 `json:"abbreviation" example:"Struct简称"`     // Struct简称
	HumpPackageName     string                 `json:"humpPackageName" example:"go文件名称"`    // go文件名称
	GvaModel            bool                   `json:"gvaModel" example:"false"`            // 是否使用gva默认Model
	AutoMigrate         bool                   `json:"autoMigrate" example:"false"`         // 是否自动迁移表结构
	AutoCreateResource  bool                   `json:"autoCreateResource" example:"false"`  // 是否自动创建资源标识
	AutoCreateApiToSql  bool                   `json:"autoCreateApiToSql" example:"false"`  // 是否自动创建api
	AutoCreateMenuToSql bool                   `json:"autoCreateMenuToSql" example:"false"` // 是否自动创建menu
	AutoCreateBtnAuth   bool                   `json:"autoCreateBtnAuth" example:"false"`   // 是否自动创建按钮权限
	OnlyTemplate        bool                   `json:"onlyTemplate" example:"false"`        // 是否只生成模板
	IsTree              bool                   `json:"isTree" example:"false"`              // 是否树形结构
	TreeJson            string                 `json:"treeJson" example:"展示的树json字段"`       // 展示的树json字段
	IsAdd               bool                   `json:"isAdd" example:"false"`               // 是否新增
	Fields              []*AutoCodeField       `json:"fields"`
	GenerateWeb         bool                   `json:"generateWeb" example:"true"`    // 是否生成web
	GenerateServer      bool                   `json:"generateServer" example:"true"` // 是否生成server
	Module              string                 `json:"-"`
	DictTypes           []string               `json:"-"`
	PrimaryField        *AutoCodeField         `json:"primaryField"`
	DataSourceMap       map[string]*DataSource `json:"-"`
	HasPic              bool                   `json:"-"`
	HasFile             bool                   `json:"-"`
	HasTimer            bool                   `json:"-"`
	NeedSort            bool                   `json:"-"`
	NeedJSON            bool                   `json:"-"`
	HasRichText         bool                   `json:"-"`
	HasDataSource       bool                   `json:"-"`
	HasSearchTimer      bool                   `json:"-"`
	HasArray            bool                   `json:"-"`
	HasExcel            bool                   `json:"-"`
}

type DataSource struct {
	DBName       string `json:"dbName"`
	Table        string `json:"table"`
	Label        string `json:"label"`
	Value        string `json:"value"`
	Association  int    `json:"association"` // 关联关系 1 一对一 2 一对多
	HasDeletedAt bool   `json:"hasDeletedAt"`
}

func (r *AutoCode) Apis() []model.SysApi {
	return []model.SysApi{
		{
			Path:        "/" + r.Abbreviation + "/" + "create" + r.StructName,
			Description: "新增" + r.Description,
			ApiGroup:    r.Description,
			Method:      "POST",
		},
		{
			Path:        "/" + r.Abbreviation + "/" + "delete" + r.StructName,
			Description: "删除" + r.Description,
			ApiGroup:    r.Description,
			Method:      "DELETE",
		},
		{
			Path:        "/" + r.Abbreviation + "/" + "delete" + r.StructName + "ByIds",
			Description: "批量删除" + r.Description,
			ApiGroup:    r.Description,
			Method:      "DELETE",
		},
		{
			Path:        "/" + r.Abbreviation + "/" + "update" + r.StructName,
			Description: "更新" + r.Description,
			ApiGroup:    r.Description,
			Method:      "PUT",
		},
		{
			Path:        "/" + r.Abbreviation + "/" + "find" + r.StructName,
			Description: "根据ID获取" + r.Description,
			ApiGroup:    r.Description,
			Method:      "GET",
		},
		{
			Path:        "/" + r.Abbreviation + "/" + "get" + r.StructName + "List",
			Description: "获取" + r.Description + "列表",
			ApiGroup:    r.Description,
			Method:      "GET",
		},
	}
}

func (r *AutoCode) Menu(template string) model.SysBaseMenu {
	component := fmt.Sprintf("features/%s/pages/%sPage.tsx", r.Package, r.StructName)
	if template != "package" {
		component = fmt.Sprintf("plugins/%s/pages/%sPage.tsx", r.Package, r.StructName)
	}
	return model.SysBaseMenu{
		ParentId:  0,
		Path:      r.Abbreviation,
		Name:      r.Abbreviation,
		Component: component,
		Meta: model.Meta{
			Title: r.Description,
			Icon:  "circle", // 默认使用circle图标
		},
	}
}

// Pretreatment 预处理
// Author [SliverHorn](https://github.com/SliverHorn)
func (r *AutoCode) Pretreatment() error {
	r.Module = global.GVA_CONFIG.AutoCode.Module
	if token.IsKeyword(r.Abbreviation) {
		r.Abbreviation = r.Abbreviation + "_"
	} // go 关键字处理
	if strings.HasSuffix(r.HumpPackageName, "test") {
		r.HumpPackageName = r.HumpPackageName + "_"
	} // test
	length := len(r.Fields)
	dict := make(map[string]string, length)
	r.DataSourceMap = make(map[string]*DataSource, length)
	for i := 0; i < length; i++ {
		if r.Fields[i].Excel {
			r.HasExcel = true
		}
		if r.Fields[i].DictType != "" {
			dict[r.Fields[i].DictType] = ""
		}
		if r.Fields[i].Sort {
			r.NeedSort = true
		}
		switch r.Fields[i].FieldType {
		case "file":
			r.HasFile = true
			r.NeedJSON = true
		case "json":
			r.NeedJSON = true
		case "array":
			r.NeedJSON = true
			r.HasArray = true
		case "video":
			r.HasPic = true
		case "richtext":
			r.HasRichText = true
		case "picture":
			r.HasPic = true
		case "pictures":
			r.HasPic = true
			r.NeedJSON = true
		case "time.Time":
			r.HasTimer = true
			if r.Fields[i].FieldSearchType != "" && r.Fields[i].FieldSearchType != "BETWEEN" && r.Fields[i].FieldSearchType != "NOT BETWEEN" {
				r.HasSearchTimer = true
			}
		}
		if r.Fields[i].DataSource != nil {
			if r.Fields[i].DataSource.Table != "" && r.Fields[i].DataSource.Label != "" && r.Fields[i].DataSource.Value != "" {
				r.HasDataSource = true
				r.Fields[i].CheckDataSource = true
				r.DataSourceMap[r.Fields[i].FieldJson] = r.Fields[i].DataSource
			}
		}
		if !r.GvaModel && r.PrimaryField == nil && r.Fields[i].PrimaryKey {
			r.PrimaryField = r.Fields[i]
		} // 自定义主键
	}
	{
		for key := range dict {
			r.DictTypes = append(r.DictTypes, key)
		}
	} // DictTypes => 字典
	{
		if r.GvaModel {
			r.PrimaryField = &AutoCodeField{
				FieldName:    "ID",
				FieldType:    "uint",
				FieldDesc:    "ID",
				FieldJson:    "ID",
				DataTypeLong: "20",
				Comment:      "主键ID",
				ColumnName:   "id",
			}
		}
	} // GvaModel
	{
		if r.IsAdd && r.PrimaryField == nil {
			r.PrimaryField = new(AutoCodeField)
		}
	} // 新增字段模式下不关注主键
	if r.Package == "" {
		return errors.New("Package为空!")
	} // 增加判断：Package不为空
	packages := []rune(r.Package)
	if len(packages) > 0 {
		if packages[0] >= 97 && packages[0] <= 122 {
			packages[0] = packages[0] - 32
		}
		r.PackageT = string(packages)
	} // PackageT 是 Package 的首字母大写
	return nil
}

func (r *AutoCode) History() SysAutoHistoryCreate {
	bytes, _ := json.Marshal(r)
	return SysAutoHistoryCreate{
		Table:       r.TableName,
		Package:     r.Package,
		Request:     string(bytes),
		StructName:  r.StructName,
		BusinessDB:  r.BusinessDB,
		Description: r.Description,
	}
}

type AutoCodeField struct {
	FieldName       string `json:"fieldName"`       // Field名
	FieldDesc       string `json:"fieldDesc"`       // 中文名
	FieldType       string `json:"fieldType"`       // Field数据类型
	FieldJson       string `json:"fieldJson"`       // FieldJson
	DataTypeLong    string `json:"dataTypeLong"`    // 数据库字段长度
	Comment         string `json:"comment"`         // 数据库字段描述
	ColumnName      string `json:"columnName"`      // 数据库字段
	FieldSearchType string `json:"fieldSearchType"` // 搜索条件
	FieldSearchHide bool   `json:"fieldSearchHide"` // 是否隐藏查询条件
	DictType        string `json:"dictType"`        // 字典
	//Front           bool        `json:"front"`           // 是否前端可见
	Form            bool        `json:"form"`            // 是否前端新建/编辑
	Table           bool        `json:"table"`           // 是否前端表格列
	Desc            bool        `json:"desc"`            // 是否前端详情
	Excel           bool        `json:"excel"`           // 是否导入/导出
	Require         bool        `json:"require"`         // 是否必填
	DefaultValue    string      `json:"defaultValue"`    // 是否必填
	ErrorText       string      `json:"errorText"`       // 校验失败文字
	Clearable       bool        `json:"clearable"`       // 是否可清空
	Sort            bool        `json:"sort"`            // 是否增加排序
	PrimaryKey      bool        `json:"primaryKey"`      // 是否主键
	DataSource      *DataSource `json:"dataSource"`      // 数据源
	CheckDataSource bool        `json:"checkDataSource"` // 是否检查数据源
	FieldIndexType  string      `json:"fieldIndexType"`  // 索引类型
}

type AutoFunc struct {
	Package         string `json:"package"`
	FuncName        string `json:"funcName"`        // 方法名称
	Router          string `json:"router"`          // 路由名称
	FuncDesc        string `json:"funcDesc"`        // 方法介绍
	BusinessDB      string `json:"businessDB"`      // 业务库
	StructName      string `json:"structName"`      // Struct名称
	PackageName     string `json:"packageName"`     // 文件名称
	Description     string `json:"description"`     // Struct中文名称
	Abbreviation    string `json:"abbreviation"`    // Struct简称
	HumpPackageName string `json:"humpPackageName"` // go文件名称
	Method          string `json:"method"`          // 方法
	IsPlugin        bool   `json:"isPlugin"`        // 是否插件
	IsAuth          bool   `json:"isAuth"`          // 是否鉴权
	IsPreview       bool   `json:"isPreview"`       // 是否预览
	IsAi            bool   `json:"isAi"`            // 是否AI
	ApiFunc         string `json:"apiFunc"`         // API方法
	ServerFunc      string `json:"serverFunc"`      // 服务方法
	JsFunc          string `json:"jsFunc"`          // JS方法
}

type InitMenu struct {
	PlugName   string `json:"plugName"`
	ParentMenu string `json:"parentMenu"`
	Menus      []uint `json:"menus"`
}

type InitApi struct {
	PlugName string `json:"plugName"`
	APIs     []uint `json:"apis"`
}

// PluginPackageRequest 插件打包请求
type PluginPackageRequest struct {
	PlugName        string                `json:"plugName" binding:"required"` // 插件名称
	Version         string                `json:"version"`                     // 版本号
	Description     string                `json:"description"`                 // 插件描述
	Author          string                `json:"author"`                      // 作者
	Category        string                `json:"category"`                    // 分类
	Tags            []string              `json:"tags"`                        // 标签
	License         string                `json:"license"`                     // 许可证
	ParentMenu      string                `json:"parentMenu"`                  // 父菜单名称
	SelectedMenus   []uint                `json:"selectedMenus"`               // 选中的菜单ID列表
	SelectedApis    []uint                `json:"selectedApis"`                // 选中的API ID列表
	PackageSettings PluginPackageSettings `json:"packageSettings"`             // 打包设置
	BuildOptions    PluginBuildOptions    `json:"buildOptions"`                // 构建选项
}

// PluginPackageSettings 插件打包设置
type PluginPackageSettings struct {
	PublicRelease  bool `json:"publicRelease"`  // 公开发布
	AllowComments  bool `json:"allowComments"`  // 允许评论
	AutoUpdate     bool `json:"autoUpdate"`     // 自动更新
	IncludeSource  bool `json:"includeSource"`  // 包含源码
	Minify         bool `json:"minify"`         // 压缩代码
	GenerateReadme bool `json:"generateReadme"` // 生成README
}

// PluginBuildOptions 插件构建选项
type PluginBuildOptions struct {
	IncludeWeb     bool   `json:"includeWeb"`     // 包含Web端
	IncludeServer  bool   `json:"includeServer"`  // 包含Server端
	WebFramework   string `json:"webFramework"`   // Web框架类型: vue, react
	ServerLanguage string `json:"serverLanguage"` // 服务端语言: go
	BuildMode      string `json:"buildMode"`      // 构建模式: development, production
	OutputFormat   string `json:"outputFormat"`   // 输出格式: zip, tar.gz
}

// PluginPackageStep 打包步骤
type PluginPackageStep struct {
	Step        int    `json:"step"`        // 步骤编号
	Name        string `json:"name"`        // 步骤名称
	Description string `json:"description"` // 步骤描述
	Status      string `json:"status"`      // 状态: pending, running, completed, failed
	Message     string `json:"message"`     // 消息
	Progress    int    `json:"progress"`    // 进度百分比
	StartTime   string `json:"startTime"`   // 开始时间
	EndTime     string `json:"endTime"`     // 结束时间
	Error       string `json:"error"`       // 错误信息
}

// PluginPackageResponse 插件打包响应
type PluginPackageResponse struct {
	Success     bool                `json:"success"`     // 是否成功
	Message     string              `json:"message"`     // 消息
	Steps       []PluginPackageStep `json:"steps"`       // 打包步骤
	DownloadUrl string              `json:"downloadUrl"` // 下载链接
	FilePath    string              `json:"filePath"`    // 文件路径
	FileSize    int64               `json:"fileSize"`    // 文件大小
	FolderUrl   string              `json:"folderUrl"`   // 文件夹路径（file://协议）
	PackageInfo PluginPackageInfo   `json:"packageInfo"` // 打包信息
}

// PluginPackageInfo 插件打包信息
type PluginPackageInfo struct {
	Name         string   `json:"name"`         // 插件名称
	Version      string   `json:"version"`      // 版本号
	Description  string   `json:"description"`  // 描述
	Author       string   `json:"author"`       // 作者
	Category     string   `json:"category"`     // 分类
	Tags         []string `json:"tags"`         // 标签
	License      string   `json:"license"`      // 许可证
	HasWeb       bool     `json:"hasWeb"`       // 是否包含Web端
	HasServer    bool     `json:"hasServer"`    // 是否包含Server端
	WebFramework string   `json:"webFramework"` // Web框架
	CreatedAt    string   `json:"createdAt"`    // 创建时间
}

type LLMAutoCode struct {
	Prompt string `json:"prompt" form:"prompt" gorm:"column:prompt;comment:提示语;type:text;"` //提示语
	Mode   string `json:"mode" form:"mode" gorm:"column:mode;comment:模式;type:text;"`        //模式
}

// PluginAction 插件操作请求
type PluginAction struct {
	PluginId string `json:"pluginId" binding:"required"` // 插件ID
}

// InstalledPlugin 已安装插件信息
type InstalledPlugin struct {
	ID               string `json:"id"`               // 插件ID
	Name             string `json:"name"`             // 插件名称
	Version          string `json:"version"`          // 插件版本
	Description      string `json:"description"`      // 插件描述
	Author           string `json:"author"`           // 插件作者
	Status           string `json:"status"`           // 插件状态: active, inactive, error
	InstallDate      string `json:"installDate"`      // 安装日期
	LastActiveDate   string `json:"lastActiveDate"`   // 最后活跃日期
	InstalledVersion string `json:"installedVersion"` // 已安装版本
	ErrorMessage     string `json:"errorMessage"`     // 错误信息
	HasWeb           bool   `json:"hasWeb"`           // 是否有Web端
	HasServer        bool   `json:"hasServer"`        // 是否有Server端
}

// PluginStats 插件统计信息
type PluginStats struct {
	Total    int `json:"total"`    // 总插件数
	Active   int `json:"active"`   // 激活插件数
	Inactive int `json:"inactive"` // 未激活插件数
	Error    int `json:"error"`    // 错误插件数
}

// PluginInstallMode 插件安装模式
type PluginInstallMode string

const (
	InstallModeInstall   PluginInstallMode = "install"   // 新安装（默认）
	InstallModeOverwrite PluginInstallMode = "overwrite" // 覆盖安装
	InstallModeUpdate    PluginInstallMode = "update"    // 更新安装
	InstallModeReinstall PluginInstallMode = "reinstall" // 重新安装
)

// PluginConflictStrategy 插件冲突处理策略
type PluginConflictStrategy string

const (
	ConflictStrategyAsk       PluginConflictStrategy = "ask"       // 询问用户
	ConflictStrategySkip      PluginConflictStrategy = "skip"      // 跳过冲突文件
	ConflictStrategyOverwrite PluginConflictStrategy = "overwrite" // 覆盖冲突文件
	ConflictStrategyBackup    PluginConflictStrategy = "backup"    // 备份后覆盖
)

// PluginInstallRequest 插件安装请求
type PluginInstallRequest struct {
	PluginId            string                 `json:"pluginId"`            // 插件ID（市场安装）
	URL                 string                 `json:"url"`                 // 插件URL
	InstallMode         PluginInstallMode      `json:"installMode"`         // 安装模式
	ConflictStrategy    PluginConflictStrategy `json:"conflictStrategy"`    // 冲突处理策略
	AutoActivate        bool                   `json:"autoActivate"`        // 安装后自动激活
	CreateBackup        bool                   `json:"createBackup"`        // 安装前创建备份
	SkipDependencyCheck bool                   `json:"skipDependencyCheck"` // 跳过依赖检查
	Force               bool                   `json:"force"`               // 强制安装
}

// PluginInstallResponse 插件安装响应
type PluginInstallResponse struct {
	Success      bool                 `json:"success"`      // 是否成功
	Message      string               `json:"message"`      // 消息
	Plugin       *InstalledPlugin     `json:"plugin"`       // 安装的插件信息
	Logs         []string             `json:"logs"`         // 安装日志
	BackupPath   string               `json:"backupPath"`   // 备份路径
	ConflictInfo []PluginConflictInfo `json:"conflictInfo"` // 冲突信息
}

// PluginConflictInfo 插件冲突信息
type PluginConflictInfo struct {
	FilePath     string `json:"filePath"`     // 冲突文件路径
	Action       string `json:"action"`       // 处理动作
	BackupPath   string `json:"backupPath"`   // 备份路径
	ErrorMessage string `json:"errorMessage"` // 错误信息
}

// PluginStatusRecord 插件状态记录（用于数据库持久化）
type PluginStatusRecord struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	PluginID  string    `json:"pluginId" gorm:"uniqueIndex;not null;comment:插件ID"`
	Status    string    `json:"status" gorm:"not null;default:'active';comment:插件状态:active,inactive,error"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// TableName 插件状态记录表名
func (PluginStatusRecord) TableName() string {
	return "plugin_status_records"
}
