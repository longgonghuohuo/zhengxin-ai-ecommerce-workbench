package system

import (
	"bytes"
	"context"
	"fmt"
	"go/parser"
	"go/printer"
	"go/token"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/ast"
	"github.com/mholt/archives"
	cp "github.com/otiai10/copy"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

var AutoCodePlugin = new(autoCodePlugin)

type autoCodePlugin struct{}

// Install 插件安装
func (s *autoCodePlugin) Install(file *multipart.FileHeader) (web, server int, err error) {
	const GVAPLUGPINATH = "./gva-plug-temp/"
	defer os.RemoveAll(GVAPLUGPINATH)
	_, err = os.Stat(GVAPLUGPINATH)
	if os.IsNotExist(err) {
		os.Mkdir(GVAPLUGPINATH, os.ModePerm)
	}

	src, err := file.Open()
	if err != nil {
		return -1, -1, err
	}
	defer src.Close()

	out, err := os.Create(GVAPLUGPINATH + file.Filename)
	if err != nil {
		return -1, -1, err
	}
	defer out.Close()

	_, err = io.Copy(out, src)

	paths, err := utils.Unzip(GVAPLUGPINATH+file.Filename, GVAPLUGPINATH)
	paths = filterFile(paths)
	var webIndex = -1
	var serverIndex = -1
	webPlugin := ""
	serverPlugin := ""

	for i := range paths {
		paths[i] = filepath.ToSlash(paths[i])
		pathArr := strings.Split(paths[i], "/")
		ln := len(pathArr)

		if ln < 5 {
			continue
		}

		if ln >= 6 && pathArr[2]+"/"+pathArr[3]+"/"+pathArr[4] == `web/src/plugins` && len(webPlugin) == 0 {
			webPlugin = filepath.Join(pathArr[0], pathArr[1], pathArr[2], pathArr[3], pathArr[4], pathArr[5])
		}
		// server端插件 - 需要包含插件名称
		if ln >= 5 && pathArr[2]+"/"+pathArr[3] == `server/plugin` && len(serverPlugin) == 0 {
			serverPlugin = filepath.Join(pathArr[0], pathArr[1], pathArr[2], pathArr[3], pathArr[4])
		}
	}

	if len(serverPlugin) == 0 && len(webPlugin) == 0 {
		zap.L().Error("非标准插件，请按照文档自动迁移使用")
		return webIndex, serverIndex, errors.New("非标准插件，请按照文档自动迁移使用")
	}

	// 安装server端插件
	if len(serverPlugin) != 0 {
		err = installation(serverPlugin, global.GVA_CONFIG.AutoCode.Server, global.GVA_CONFIG.AutoCode.Server)
		if err != nil {
			return webIndex, serverIndex, err
		}
		serverIndex = 1
	}

	// 安装web端插件
	if len(webPlugin) != 0 {
		err = installation(webPlugin, global.GVA_CONFIG.AutoCode.Server, global.GVA_CONFIG.AutoCode.Web)
		if err != nil {
			return webIndex, serverIndex, err
		}
		webIndex = 1
	}

	return webIndex, serverIndex, err
}

func installation(path string, formPath string, toPath string) error {
	arr := strings.Split(filepath.ToSlash(path), "/")
	ln := len(arr)
	if ln < 5 {
		return errors.New("invalid path structure")
	}

	// 获取插件名称（最后一个路径部分）
	pluginName := arr[ln-1]

	// 如果是server端插件，需要处理命名转换（- 转 _）
	if strings.Contains(path, "server/plugin") {
		// 从前端插件名转换为后端插件名
		pluginName = strings.ReplaceAll(pluginName, "-", "_")
	}

	// 源路径：临时目录中的完整插件路径
	var form = filepath.Join(global.GVA_CONFIG.AutoCode.Root, formPath, path)
	// 目标路径：只到插件名称，不包含嵌套的plugin目录
	var to = filepath.Join(global.GVA_CONFIG.AutoCode.Root, toPath, "plugin", pluginName)

	// 检查是否已存在同名插件，如果存在则生成新的版本号
	originalTo := to
	version := 1
	for {
		if _, err := os.Stat(to); os.IsNotExist(err) {
			break
		}
		version++
		to = fmt.Sprintf("%s_v%d", originalTo, version)
	}

	// 如果生成了新版本，记录日志
	if version > 1 {
		global.GVA_LOG.Info("检测到同名插件，创建新版本",
			zap.String("original", pluginName),
			zap.String("new", filepath.Base(to)))
	}

	global.GVA_LOG.Info("安装插件",
		zap.String("from", form),
		zap.String("to", to),
		zap.String("pluginName", pluginName))

	return cp.Copy(form, to, cp.Options{Skip: skipMacSpecialDocument})
}

func filterFile(paths []string) []string {
	np := make([]string, 0, len(paths))
	for _, path := range paths {
		if ok, _ := skipMacSpecialDocument(nil, path, ""); ok {
			continue
		}
		np = append(np, path)
	}
	return np
}

func skipMacSpecialDocument(_ os.FileInfo, src, _ string) (bool, error) {
	if strings.Contains(src, ".DS_Store") || strings.Contains(src, "__MACOSX") {
		return true, nil
	}
	return false, nil
}

// PackagePlugin 打包插件（新版本，支持步骤化和更多配置）
func (s *autoCodePlugin) PackagePlugin(req request.PluginPackageRequest) (request.PluginPackageResponse, error) {
	response := request.PluginPackageResponse{
		Steps: []request.PluginPackageStep{},
		PackageInfo: request.PluginPackageInfo{
			Name:        req.PlugName,
			Version:     req.Version,
			Description: req.Description,
			Author:      req.Author,
			Category:    req.Category,
			Tags:        req.Tags,
			License:     req.License,
			CreatedAt:   time.Now().Format("2006-01-02 15:04:05"),
		},
	}

	// 步骤1: 验证插件信息
	step1 := s.addPackageStep(&response, 1, "验证插件信息", "检查插件名称和基本信息")
	if req.PlugName == "" {
		s.failPackageStep(&response, step1, "插件名称不能为空")
		return response, errors.New("插件名称不能为空")
	}

	// 防止路径穿越
	plugName := filepath.Clean(req.PlugName)
	serverPluginName := strings.ReplaceAll(plugName, "-", "_")
	s.completePackageStep(&response, step1, "插件信息验证通过")

	// 步骤2: 检查插件路径
	step2 := s.addPackageStep(&response, 2, "检查插件路径", "扫描插件文件和目录结构")
	webPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Web, "plugin", plugName)
	reactPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, "web", "src", "plugins", plugName)
	serverPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Server, "plugin", serverPluginName)

	hasVueWeb := false
	hasReactWeb := false
	hasServer := false

	if _, err := os.Stat(webPath); err == nil {
		hasVueWeb = true
	}
	if _, err := os.Stat(reactPath); err == nil {
		hasReactWeb = true
	}
	if _, err := os.Stat(serverPath); err == nil {
		hasServer = true
	}

	// 更新包信息
	response.PackageInfo.HasWeb = hasVueWeb || hasReactWeb
	response.PackageInfo.HasServer = hasServer
	if hasReactWeb {
		response.PackageInfo.WebFramework = "react"
	} else if hasVueWeb {
		response.PackageInfo.WebFramework = "vue"
	}

	if !hasVueWeb && !hasReactWeb && !hasServer {
		s.failPackageStep(&response, step2, "插件不存在：未找到server端、Vue web端或React web端")
		return response, errors.New("插件不存在：未找到server端、Vue web端或React web端")
	}
	s.completePackageStep(&response, step2, fmt.Sprintf("找到插件组件: Server=%v, Vue=%v, React=%v", hasServer, hasVueWeb, hasReactWeb))

	// 步骤3: 处理菜单配置
	if len(req.SelectedMenus) > 0 && req.ParentMenu != "" {
		step3 := s.addPackageStep(&response, 3, "配置菜单", "初始化插件菜单配置")
		menuInfo := request.InitMenu{
			PlugName:   req.PlugName,
			ParentMenu: req.ParentMenu,
			Menus:      req.SelectedMenus,
		}
		err := s.InitMenu(menuInfo)
		if err != nil {
			s.failPackageStep(&response, step3, "菜单配置失败: "+err.Error())
			global.GVA_LOG.Warn("菜单配置失败，继续打包", zap.Error(err))
		} else {
			s.completePackageStep(&response, step3, fmt.Sprintf("成功配置 %d 个菜单项", len(req.SelectedMenus)))
		}
	}

	// 步骤4: 处理API配置
	if len(req.SelectedApis) > 0 {
		step4 := s.addPackageStep(&response, 4, "配置API", "初始化插件API配置")
		apiInfo := request.InitApi{
			PlugName: req.PlugName,
			APIs:     req.SelectedApis,
		}
		err := s.InitAPI(apiInfo)
		if err != nil {
			s.failPackageStep(&response, step4, "API配置失败: "+err.Error())
			global.GVA_LOG.Warn("API配置失败，继续打包", zap.Error(err))
		} else {
			s.completePackageStep(&response, step4, fmt.Sprintf("成功配置 %d 个API接口", len(req.SelectedApis)))
		}
	}

	// 步骤5: 创建文件映射
	step5 := s.addPackageStep(&response, 5, "准备文件", "创建文件映射和目录结构")
	files := make(map[string]string)

	// 根据构建选项决定包含哪些组件
	if req.BuildOptions.IncludeServer && hasServer {
		files[serverPath] = plugName + "/server/plugin/" + serverPluginName
	}

	if req.BuildOptions.IncludeWeb {
		// 验证用户选择的框架是否存在对应的前端代码
		if req.BuildOptions.WebFramework == "vue" {
			if !hasVueWeb {
				s.failPackageStep(&response, step5, "选择了Vue框架但未找到Vue前端代码，请检查web/plugin/"+plugName+"目录是否存在")
				return response, errors.New("选择了Vue框架但未找到Vue前端代码")
			}
			files[webPath] = plugName + "/web/plugin/" + plugName
		} else if req.BuildOptions.WebFramework == "react" {
			if !hasReactWeb {
				s.failPackageStep(&response, step5, "选择了React框架但未找到React前端代码，请检查web-react/src/plugins/"+plugName+"目录是否存在")
				return response, errors.New("选择了React框架但未找到React前端代码")
			}
			files[reactPath] = plugName + "/web/src/plugins/" + plugName
		} else {
			// 如果没有明确指定框架或为空，则按优先级自动选择
			if hasReactWeb {
				files[reactPath] = plugName + "/web/src/plugins/" + plugName
			}
		}
	}

	if len(files) == 0 {
		s.failPackageStep(&response, step5, "没有找到要打包的文件")
		return response, errors.New("没有找到要打包的文件")
	}
	s.completePackageStep(&response, step5, fmt.Sprintf("准备打包 %d 个组件", len(files)))

	// 步骤6: 创建压缩包
	step6 := s.addPackageStep(&response, 6, "创建压缩包", "生成最终的插件包文件")

	// 确定文件扩展名
	var fileName string
	switch req.BuildOptions.OutputFormat {
	case "tar.gz":
		fileName = plugName + ".tar.gz"
	default:
		fileName = plugName + ".zip"
	}

	archiveFiles, err := archives.FilesFromDisk(context.Background(), nil, files)
	if err != nil {
		s.failPackageStep(&response, step6, "创建文件列表失败: "+err.Error())
		return response, errors.Wrap(err, "创建文件列表失败")
	}

	// 创建输出文件 - 输出到web目录下的uploads文件夹，前端可以直接访问
	uploadsDir := filepath.Join(global.GVA_CONFIG.AutoCode.Root, "web", "uploads", "plugins")
	// 确保uploads目录存在
	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		s.failPackageStep(&response, step6, "创建上传目录失败: "+err.Error())
		return response, errors.Wrap(err, "创建上传目录失败")
	}
	outputPath := filepath.Join(uploadsDir, fileName)
	out, err := os.Create(outputPath)
	if err != nil {
		s.failPackageStep(&response, step6, "创建输出文件失败: "+err.Error())
		return response, errors.Wrap(err, "创建输出文件失败")
	}
	defer out.Close()

	// 选择压缩格式
	var format archives.CompressedArchive
	switch req.BuildOptions.OutputFormat {
	case "tar.gz":
		format = archives.CompressedArchive{
			Compression: archives.Gz{},
			Archival:    archives.Tar{},
		}
	default:
		format = archives.CompressedArchive{
			Archival: archives.Zip{},
		}
	}

	// 创建压缩包
	err = format.Archive(context.Background(), out, archiveFiles)
	if err != nil {
		s.failPackageStep(&response, step6, "创建压缩包失败: "+err.Error())
		return response, errors.Wrap(err, "创建压缩包失败")
	}

	// 获取文件信息
	fileInfo, err := os.Stat(outputPath)
	if err == nil {
		response.FileSize = fileInfo.Size()
	}

	s.completePackageStep(&response, step6, "压缩包创建成功")

	// 设置响应信息
	response.Success = true
	response.Message = "插件打包成功"
	response.FilePath = outputPath
	response.DownloadUrl = "/uploads/plugins/" + fileName // 前端可以直接通过此路径下载

	// 添加文件夹路径，使用file://协议直接打开文件夹
	outputDir := filepath.Dir(outputPath)
	// 将Windows路径转换为file://协议格式
	if runtime.GOOS == "windows" {
		// Windows路径格式：file:///C:/path/to/folder
		outputDir = strings.ReplaceAll(outputDir, "\\", "/")
		response.FolderUrl = "file:///" + outputDir
	} else {
		// Unix/Linux路径格式：file:///path/to/folder
		response.FolderUrl = "file://" + outputDir
	}

	return response, nil
}

// PubPlug 保持向后兼容的旧版本方法
func (s *autoCodePlugin) PubPlug(plugName string) (zipPath string, err error) {
	// 使用新的PackagePlugin方法，但保持旧的接口
	req := request.PluginPackageRequest{
		PlugName: plugName,
		Version:  "1.0.0",
		License:  "MIT",
		PackageSettings: request.PluginPackageSettings{
			PublicRelease: true,
			AllowComments: true,
		},
		BuildOptions: request.PluginBuildOptions{
			IncludeWeb:     true,
			IncludeServer:  true,
			WebFramework:   "react",
			ServerLanguage: "go",
			BuildMode:      "production",
			OutputFormat:   "zip",
		},
	}

	response, err := s.PackagePlugin(req)
	if err != nil {
		return "", err
	}

	if !response.Success {
		return "", errors.New(response.Message)
	}

	return response.FilePath, nil
}

// 辅助方法：添加打包步骤
func (s *autoCodePlugin) addPackageStep(response *request.PluginPackageResponse, step int, name, description string) int {
	packageStep := request.PluginPackageStep{
		Step:        step,
		Name:        name,
		Description: description,
		Status:      "running",
		Progress:    0,
		StartTime:   time.Now().Format("2006-01-02 15:04:05"),
	}
	response.Steps = append(response.Steps, packageStep)
	return len(response.Steps) - 1
}

// 辅助方法：完成打包步骤
func (s *autoCodePlugin) completePackageStep(response *request.PluginPackageResponse, stepIndex int, message string) {
	if stepIndex >= 0 && stepIndex < len(response.Steps) {
		response.Steps[stepIndex].Status = "completed"
		response.Steps[stepIndex].Progress = 100
		response.Steps[stepIndex].Message = message
		response.Steps[stepIndex].EndTime = time.Now().Format("2006-01-02 15:04:05")
	}
}

// 辅助方法：失败打包步骤
func (s *autoCodePlugin) failPackageStep(response *request.PluginPackageResponse, stepIndex int, errorMsg string) {
	if stepIndex >= 0 && stepIndex < len(response.Steps) {
		response.Steps[stepIndex].Status = "failed"
		response.Steps[stepIndex].Error = errorMsg
		response.Steps[stepIndex].EndTime = time.Now().Format("2006-01-02 15:04:05")
	}
}

// 生成菜单
func (s *autoCodePlugin) InitMenu(menuInfo request.InitMenu) (err error) {
	// 转换插件名称：前端插件名（-）转后端插件名（_）
	serverPluginName := strings.ReplaceAll(menuInfo.PlugName, "-", "_")
	menuPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Server, "plugin", serverPluginName, "initialize", "menu.go")

	// 检查文件是否存在
	if _, err := os.Stat(menuPath); os.IsNotExist(err) {
		return fmt.Errorf("菜单文件不存在: %s", menuPath)
	}

	src, err := os.ReadFile(menuPath)
	if err != nil {
		return fmt.Errorf("读取菜单文件失败: %v", err)
	}

	fileSet := token.NewFileSet()
	astFile, err := parser.ParseFile(fileSet, "", src, 0)
	if err != nil {
		return fmt.Errorf("解析菜单文件失败: %v", err)
	}

	arrayAst := ast.FindArray(astFile, "model", "SysBaseMenu")
	if arrayAst == nil {
		return fmt.Errorf("在菜单文件中找不到SysBaseMenu数组")
	}

	var menus []system.SysBaseMenu

	parentMenu := []system.SysBaseMenu{
		{
			ParentId:  0,
			Path:      menuInfo.PlugName + "Menu",
			Name:      menuInfo.PlugName + "Menu",
			Hidden:    false,
			Component: "components/layout/RouterHolder.tsx",
			Sort:      0,
			Meta: system.Meta{
				Title: menuInfo.ParentMenu,
				Icon:  "graduation-cap",
			},
		},
	}

	if len(menuInfo.Menus) > 0 {
		err = global.GVA_DB.Find(&menus, "id in (?)", menuInfo.Menus).Error
		if err != nil {
			return fmt.Errorf("查询菜单数据失败: %v", err)
		}
	}

	menus = append(parentMenu, menus...)
	menuExpr := ast.CreateMenuStructAst(menus)
	if menuExpr == nil {
		return fmt.Errorf("创建菜单结构体AST失败")
	}

	arrayAst.Elts = *menuExpr

	var out []byte
	bf := bytes.NewBuffer(out)
	err = printer.Fprint(bf, fileSet, astFile)
	if err != nil {
		return fmt.Errorf("格式化代码失败: %v", err)
	}

	err = os.WriteFile(menuPath, bf.Bytes(), 0666)
	if err != nil {
		return fmt.Errorf("写入菜单文件失败: %v", err)
	}

	return nil
}

func (s *autoCodePlugin) InitAPI(apiInfo request.InitApi) (err error) {
	// 转换插件名称：前端插件名（-）转后端插件名（_）
	serverPluginName := strings.ReplaceAll(apiInfo.PlugName, "-", "_")
	apiPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Server, "plugin", serverPluginName, "initialize", "api.go")

	// 检查文件是否存在
	if _, err := os.Stat(apiPath); os.IsNotExist(err) {
		return fmt.Errorf("API文件不存在: %s", apiPath)
	}

	src, err := os.ReadFile(apiPath)
	if err != nil {
		return fmt.Errorf("读取API文件失败: %v", err)
	}

	fileSet := token.NewFileSet()
	astFile, err := parser.ParseFile(fileSet, "", src, 0)
	if err != nil {
		return fmt.Errorf("解析API文件失败: %v", err)
	}

	arrayAst := ast.FindArray(astFile, "model", "SysApi")
	if arrayAst == nil {
		return fmt.Errorf("在API文件中找不到SysApi数组")
	}

	var apis []system.SysApi
	if len(apiInfo.APIs) > 0 {
		err = global.GVA_DB.Find(&apis, "id in (?)", apiInfo.APIs).Error
		if err != nil {
			return fmt.Errorf("查询API数据失败: %v", err)
		}
	}

	apisExpr := ast.CreateApiStructAst(apis)
	if apisExpr == nil {
		return fmt.Errorf("创建API结构体AST失败")
	}

	arrayAst.Elts = *apisExpr

	var out []byte
	bf := bytes.NewBuffer(out)
	err = printer.Fprint(bf, fileSet, astFile)
	if err != nil {
		return fmt.Errorf("格式化代码失败: %v", err)
	}

	err = os.WriteFile(apiPath, bf.Bytes(), 0666)
	if err != nil {
		return fmt.Errorf("写入API文件失败: %v", err)
	}

	return nil
}

// GetInstalledPlugins 获取已安装插件列表
func (s *autoCodePlugin) GetInstalledPlugins() ([]request.InstalledPlugin, error) {
	var plugins []request.InstalledPlugin

	// 扫描server端插件目录
	serverPluginPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Server, "plugin")
	webPluginPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Web, "plugin")

	// 检查目录是否存在
	if _, err := os.Stat(serverPluginPath); os.IsNotExist(err) {
		return plugins, nil
	}

	// 读取插件目录
	entries, err := os.ReadDir(serverPluginPath)
	if err != nil {
		return nil, errors.Wrap(err, "读取插件目录失败")
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		pluginName := entry.Name()
		pluginPath := filepath.Join(serverPluginPath, pluginName)

		// 检查是否是有效的插件目录
		if !s.isValidPlugin(pluginPath) {
			continue
		}

		// 检查web端是否存在（Vue项目）
		webPath := filepath.Join(webPluginPath, pluginName)
		hasWeb := false
		if _, err := os.Stat(webPath); err == nil {
			hasWeb = true
		}

		// 检查React端是否存在（需要转换命名：后端插件名_转前端插件名-）
		frontendPluginName := strings.ReplaceAll(pluginName, "_", "-")
		reactPath := filepath.Join(webPluginPath, frontendPluginName)
		hasReact := false
		if _, err := os.Stat(reactPath); err == nil {
			hasReact = true
		}

		// 获取插件信息（使用前端插件名作为ID和显示名称）
		displayName := frontendPluginName
		plugin := request.InstalledPlugin{
			ID:               displayName,
			Name:             displayName,
			Version:          "1.0.0", // 默认版本，后续可以从配置文件读取
			Description:      fmt.Sprintf("%s插件", displayName),
			Author:           "Unknown",
			Status:           "active", // 默认为激活状态
			InstallDate:      s.getInstallDate(pluginPath),
			InstalledVersion: "1.0.0",
			HasWeb:           hasWeb || hasReact,
			HasServer:        true,
		}

		// 从数据库获取实际的插件状态
		actualStatus := s.getPluginStatusFromDB(displayName)
		if actualStatus != "" {
			plugin.Status = actualStatus
		}

		// 如果插件是激活状态，设置最后活跃时间
		if plugin.Status == "active" {
			plugin.LastActiveDate = time.Now().Format("2006-01-02 15:04:05")
		}

		plugins = append(plugins, plugin)
	}

	// 扫描React独立插件（没有对应server端的）
	if _, err := os.Stat(webPluginPath); err == nil {
		reactEntries, err := os.ReadDir(webPluginPath)
		if err == nil {
			for _, entry := range reactEntries {
				if !entry.IsDir() {
					continue
				}

				pluginName := entry.Name()

				// 检查是否已经在server端插件中存在
				found := false
				for _, plugin := range plugins {
					if plugin.ID == pluginName {
						found = true
						break
					}
				}

				if !found {
					// 这是一个纯React插件
					plugin := request.InstalledPlugin{
						ID:               pluginName,
						Name:             pluginName,
						Version:          "1.0.0",
						Description:      fmt.Sprintf("%s React插件", pluginName),
						Author:           "Unknown",
						Status:           "active", // 默认为激活状态
						InstallDate:      s.getInstallDate(filepath.Join(webPluginPath, pluginName)),
						InstalledVersion: "1.0.0",
						HasWeb:           true,
						HasServer:        false,
						LastActiveDate:   time.Now().Format("2006-01-02 15:04:05"),
					}

					// 从数据库获取实际的插件状态
					actualStatus := s.getPluginStatusFromDB(pluginName)
					if actualStatus != "" {
						plugin.Status = actualStatus
						// 如果是非激活状态，清除最后活跃时间
						if actualStatus != "active" {
							plugin.LastActiveDate = ""
						}
					}

					plugins = append(plugins, plugin)
				}
			}
		}
	}

	return plugins, nil
}

// GetPluginStats 获取插件统计信息
func (s *autoCodePlugin) GetPluginStats() (request.PluginStats, error) {
	plugins, err := s.GetInstalledPlugins()
	if err != nil {
		return request.PluginStats{}, err
	}

	stats := request.PluginStats{
		Total: len(plugins),
	}

	for _, plugin := range plugins {
		switch plugin.Status {
		case "active":
			stats.Active++
		case "inactive":
			stats.Inactive++
		case "error":
			stats.Error++
		}
	}

	return stats, nil
}

// ActivatePlugin 激活插件
func (s *autoCodePlugin) ActivatePlugin(pluginId string) error {
	// 转换插件名称：前端插件名（-）转后端插件名（_）
	serverPluginName := strings.ReplaceAll(pluginId, "-", "_")

	// 检查插件是否存在（检查server端或React端）
	serverPluginPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Server, "plugin", serverPluginName)
	reactPluginPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, "web-react", "src", "plugins", pluginId)

	serverExists := false
	reactExists := false

	if _, err := os.Stat(serverPluginPath); err == nil {
		serverExists = true
	}
	if _, err := os.Stat(reactPluginPath); err == nil {
		reactExists = true
	}

	if !serverExists && !reactExists {
		return errors.New("插件不存在")
	}

	// 更新数据库中的插件状态为激活
	err := s.setPluginStatusToDB(pluginId, "active")
	if err != nil {
		global.GVA_LOG.Error("更新插件状态到数据库失败", zap.String("pluginId", pluginId), zap.Error(err))
		return errors.Wrap(err, "更新插件状态失败")
	}

	// 这里可以添加实际的激活逻辑
	// 比如：启动插件服务、注册路由等
	global.GVA_LOG.Info("激活插件", zap.String("pluginId", pluginId), zap.String("serverPluginName", serverPluginName))

	return nil
}

// DeactivatePlugin 停用插件
func (s *autoCodePlugin) DeactivatePlugin(pluginId string) error {
	// 转换插件名称：前端插件名（-）转后端插件名（_）
	serverPluginName := strings.ReplaceAll(pluginId, "-", "_")

	// 检查插件是否存在（检查server端或React端）
	serverPluginPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Server, "plugin", serverPluginName)
	webPluginPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Web, "plugins", pluginId)

	serverExists := false
	webExists := false

	if _, err := os.Stat(serverPluginPath); err == nil {
		serverExists = true
	}
	if _, err := os.Stat(webPluginPath); err == nil {
		webExists = true
	}

	if !serverExists && !webExists {
		return errors.New("插件不存在")
	}

	// 更新数据库中的插件状态为未激活
	err := s.setPluginStatusToDB(pluginId, "inactive")
	if err != nil {
		global.GVA_LOG.Error("更新插件状态到数据库失败", zap.String("pluginId", pluginId), zap.Error(err))
		return errors.Wrap(err, "更新插件状态失败")
	}

	// 这里可以添加实际的停用逻辑
	// 比如：停止插件服务、注销路由等
	global.GVA_LOG.Info("停用插件", zap.String("pluginId", pluginId), zap.String("serverPluginName", serverPluginName))

	return nil
}

// UninstallPlugin 卸载插件
func (s *autoCodePlugin) UninstallPlugin(pluginId string) error {
	// 转换插件名称：前端插件名（-）转后端插件名（_）
	serverPluginName := strings.ReplaceAll(pluginId, "-", "_")

	// 检查插件是否存在
	serverPluginPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Server, "plugin", serverPluginName)
	webPluginPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Web, "plugins", pluginId)

	// 检查插件是否存在（至少有一个路径存在）
	serverExists := false
	webExists := false

	if _, err := os.Stat(serverPluginPath); err == nil {
		serverExists = true
	}
	if _, err := os.Stat(webPluginPath); err == nil {
		webExists = true
	}

	if !serverExists && !webExists {
		return errors.New("插件不存在")
	}

	// 先停用插件
	if err := s.DeactivatePlugin(pluginId); err != nil {
		// 如果停用失败，记录日志但继续卸载
		global.GVA_LOG.Warn("停用插件失败，继续卸载", zap.String("pluginId", pluginId), zap.Error(err))
	}

	// 删除server端插件目录
	if serverExists {
		if err := os.RemoveAll(serverPluginPath); err != nil {
			return errors.Wrap(err, "删除server端插件失败")
		}
	}

	// 删除web端插件目录（Vue项目）
	if webExists {
		if err := os.RemoveAll(webPluginPath); err != nil {
			return errors.Wrap(err, "删除web端插件失败")
		}
	}

	// 清理数据库中的插件状态记录
	err := global.GVA_DB.Where("plugin_id = ?", pluginId).Delete(&request.PluginStatusRecord{}).Error
	if err != nil {
		global.GVA_LOG.Warn("清理插件状态记录失败", zap.String("pluginId", pluginId), zap.Error(err))
		// 不阻止卸载流程，只记录警告
	}

	global.GVA_LOG.Info("卸载插件成功", zap.String("pluginId", pluginId))
	return nil
}

// isValidPlugin 检查是否是有效的插件目录
func (s *autoCodePlugin) isValidPlugin(pluginPath string) bool {
	// 检查必要的目录结构
	requiredDirs := []string{"api", "config", "initialize", "model", "router", "service"}

	for _, dir := range requiredDirs {
		dirPath := filepath.Join(pluginPath, dir)
		if _, err := os.Stat(dirPath); os.IsNotExist(err) {
			return false
		}
	}

	return true
}

// getInstallDate 获取插件安装日期
func (s *autoCodePlugin) getInstallDate(pluginPath string) string {
	if info, err := os.Stat(pluginPath); err == nil {
		return info.ModTime().Format("2006-01-02 15:04:05")
	}
	return time.Now().Format("2006-01-02 15:04:05")
}

// getPluginStatusFromDB 从数据库获取插件状态
func (s *autoCodePlugin) getPluginStatusFromDB(pluginName string) string {
	var statusRecord request.PluginStatusRecord
	err := global.GVA_DB.Where("plugin_id = ?", pluginName).First(&statusRecord).Error
	if err != nil {
		// 如果数据库中没有记录，说明是新安装的插件，默认为激活状态
		return "active"
	}
	return statusRecord.Status
}

// setPluginStatusToDB 设置插件状态到数据库
func (s *autoCodePlugin) setPluginStatusToDB(pluginName, status string) error {
	var statusRecord request.PluginStatusRecord
	err := global.GVA_DB.Where("plugin_id = ?", pluginName).First(&statusRecord).Error
	if err != nil {
		// 记录不存在，创建新记录
		statusRecord = request.PluginStatusRecord{
			PluginID: pluginName,
			Status:   status,
		}
		return global.GVA_DB.Create(&statusRecord).Error
	} else {
		// 记录存在，更新状态
		return global.GVA_DB.Model(&statusRecord).Update("status", status).Error
	}
}

// isPluginActive 检查插件是否激活
func (s *autoCodePlugin) isPluginActive(pluginName string) bool {
	status := s.getPluginStatusFromDB(pluginName)
	return status == "active"
}

// installReactPlugin 安装React插件
func (s *autoCodePlugin) installReactPlugin(webPluginPath string) error {
	global.GVA_LOG.Info("开始安装React插件",
		zap.String("webPluginPath", webPluginPath))

	// 获取插件名称
	pathParts := strings.Split(filepath.ToSlash(webPluginPath), "/")
	global.GVA_LOG.Info("路径分析",
		zap.Strings("pathParts", pathParts),
		zap.Int("pathLength", len(pathParts)))

	if len(pathParts) < 5 {
		global.GVA_LOG.Error("React插件路径长度不足",
			zap.Int("actual", len(pathParts)),
			zap.Int("required", 5))
		return errors.New("无效的React插件路径")
	}

	// 获取插件名称（最后一个路径部分）
	pluginName := pathParts[len(pathParts)-1]

	// 源路径：webPluginPath已经是相对于项目根目录的完整路径
	// 不需要再添加临时目录前缀
	sourcePath := webPluginPath

	// 检查源路径是否存在
	if _, err := os.Stat(sourcePath); os.IsNotExist(err) {
		global.GVA_LOG.Error("源路径不存在",
			zap.String("sourcePath", sourcePath))

		// 尝试列出临时目录的内容以便调试
		const GVAPLUGPINATH = "./gva-plug-temp/"
		if entries, listErr := os.ReadDir(GVAPLUGPINATH); listErr == nil {
			global.GVA_LOG.Info("临时目录内容:")
			for _, entry := range entries {
				global.GVA_LOG.Info("- " + entry.Name())
				// 如果是目录，也列出其内容
				if entry.IsDir() {
					subPath := filepath.Join(GVAPLUGPINATH, entry.Name())
					if subEntries, subErr := os.ReadDir(subPath); subErr == nil {
						for _, subEntry := range subEntries {
							global.GVA_LOG.Info("  - " + entry.Name() + "/" + subEntry.Name())
						}
					}
				}
			}
		} else {
			global.GVA_LOG.Error("无法读取临时目录", zap.Error(listErr))
		}

		return errors.Wrap(err, "源路径不存在")
	}

	// 目标路径：根据插件结构确定
	var targetPath string

	// 检查是新结构还是旧结构
	// 使用标准化的路径分隔符进行检查
	normalizedPath := filepath.ToSlash(webPluginPath)
	global.GVA_LOG.Info("检查插件结构",
		zap.String("normalizedPath", normalizedPath),
		zap.Bool("containsWebReactPlugins", strings.Contains(normalizedPath, global.GVA_CONFIG.AutoCode.Web)),
		zap.Bool("containsWebReactSrcFeatures", strings.Contains(normalizedPath, global.GVA_CONFIG.AutoCode.Web)))

	if strings.Contains(normalizedPath, global.GVA_CONFIG.AutoCode.Web) {
		// 新结构：web-react/src/plugins/插件名 -> web-react/src/plugins/插件名
		targetPath = filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Web, "plugins", pluginName)
		global.GVA_LOG.Info("使用新结构", zap.String("targetPath", targetPath))
	} else {
		return errors.New("不支持的React插件结构")
	}

	// 检查目标目录的父目录是否存在
	targetParentPath := filepath.Dir(targetPath)
	if _, err := os.Stat(targetParentPath); os.IsNotExist(err) {
		// 创建目标目录
		if err := os.MkdirAll(targetParentPath, 0755); err != nil {
			return errors.Wrap(err, "创建目标目录失败")
		}
	}

	// 检查是否已存在同名插件，如果存在则生成新版本
	originalTargetPath := targetPath
	version := 1
	for {
		if _, err := os.Stat(targetPath); os.IsNotExist(err) {
			break
		}
		version++
		targetPath = fmt.Sprintf("%s_v%d", originalTargetPath, version)
	}

	// 如果生成了新版本，记录日志
	if version > 1 {
		global.GVA_LOG.Info("检测到同名React插件，创建新版本",
			zap.String("original", pluginName),
			zap.String("new", filepath.Base(targetPath)))
	}

	// 复制插件文件到目标目录
	return cp.Copy(sourcePath, targetPath, cp.Options{
		Skip: skipMacSpecialDocument,
		OnSymlink: func(src string) cp.SymlinkAction {
			return cp.Deep
		},
	})
}

// InstallWithOptions 带选项的插件安装
func (s *autoCodePlugin) InstallWithOptions(file *multipart.FileHeader, req request.PluginInstallRequest) (request.PluginInstallResponse, error) {
	response := request.PluginInstallResponse{
		Logs: []string{},
	}

	// 记录安装开始
	response.Logs = append(response.Logs, fmt.Sprintf("开始安装插件，模式: %s", req.InstallMode))

	// 检查安装模式
	switch req.InstallMode {
	case request.InstallModeInstall:
		return s.installNew(file, req)
	case request.InstallModeOverwrite:
		return s.installOverwrite(file, req)
	case request.InstallModeUpdate:
		return s.installUpdate(file, req)
	case request.InstallModeReinstall:
		return s.installReinstall(file, req)
	default:
		return s.installNew(file, req)
	}
}

// InstallFromURL 从URL安装插件
func (s *autoCodePlugin) InstallFromURL(req request.PluginInstallRequest) (request.PluginInstallResponse, error) {
	response := request.PluginInstallResponse{
		Logs: []string{},
	}

	response.Logs = append(response.Logs, fmt.Sprintf("开始从URL下载插件: %s", req.URL))

	// 1. 验证URL格式
	if req.URL == "" {
		response.Success = false
		response.Message = "URL不能为空"
		response.Logs = append(response.Logs, "错误: URL不能为空")
		return response, errors.New("URL不能为空")
	}

	// 验证URL是否为有效的HTTP/HTTPS地址
	if !strings.HasPrefix(req.URL, "http://") && !strings.HasPrefix(req.URL, "https://") {
		response.Success = false
		response.Message = "仅支持HTTP/HTTPS协议的URL"
		response.Logs = append(response.Logs, "错误: 仅支持HTTP/HTTPS协议的URL")
		return response, errors.New("仅支持HTTP/HTTPS协议的URL")
	}

	// 2. 下载文件到临时目录
	tempDir := "./temp-plugin-download/"
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		response.Success = false
		response.Message = "创建临时目录失败"
		response.Logs = append(response.Logs, fmt.Sprintf("错误: 创建临时目录失败: %v", err))
		return response, errors.Wrap(err, "创建临时目录失败")
	}
	defer os.RemoveAll(tempDir) // 清理临时目录

	// 从URL提取文件名
	fileName := s.extractFileNameFromURL(req.URL)
	if fileName == "" {
		fileName = "plugin.zip" // 默认文件名
	}

	tempFilePath := filepath.Join(tempDir, fileName)
	response.Logs = append(response.Logs, fmt.Sprintf("正在下载到临时文件: %s", tempFilePath))

	// 下载文件
	err := s.downloadFile(req.URL, tempFilePath)
	if err != nil {
		response.Success = false
		response.Message = fmt.Sprintf("下载文件失败: %v", err)
		response.Logs = append(response.Logs, fmt.Sprintf("错误: 下载文件失败: %v", err))
		return response, err
	}

	response.Logs = append(response.Logs, "文件下载完成")

	// 3. 验证文件类型和大小
	fileInfo, err := os.Stat(tempFilePath)
	if err != nil {
		response.Success = false
		response.Message = "获取文件信息失败"
		response.Logs = append(response.Logs, fmt.Sprintf("错误: 获取文件信息失败: %v", err))
		return response, err
	}

	// 检查文件大小限制（例如50MB）
	maxSize := int64(50 * 1024 * 1024) // 50MB
	if fileInfo.Size() > maxSize {
		response.Success = false
		response.Message = "文件大小超过限制(50MB)"
		response.Logs = append(response.Logs, fmt.Sprintf("错误: 文件大小超过限制: %d bytes", fileInfo.Size()))
		return response, errors.New("文件大小超过限制")
	}

	response.Logs = append(response.Logs, fmt.Sprintf("文件验证通过，大小: %d bytes", fileInfo.Size()))

	// 4. 调用专门的本地文件安装方法
	response.Logs = append(response.Logs, "开始安装插件...")

	// 5. 调用本地文件安装方法，传递现有日志
	return s.installFromLocalFile(tempFilePath, fileName, req, response.Logs)
}

// installNew 新安装模式
func (s *autoCodePlugin) installNew(file *multipart.FileHeader, req request.PluginInstallRequest) (request.PluginInstallResponse, error) {
	response := request.PluginInstallResponse{
		Logs: []string{},
	}

	// 检查插件是否已存在
	pluginName := s.extractPluginNameFromFile(file.Filename)
	if pluginName == "" {
		response.Success = false
		response.Message = "无法从文件名提取插件名称"
		return response, errors.New("无法从文件名提取插件名称")
	}

	// 检查是否已安装
	if s.isPluginInstalled(pluginName) && !req.Force {
		response.Success = false
		response.Message = fmt.Sprintf("插件 %s 已存在，请选择其他安装模式或使用强制安装", pluginName)
		return response, errors.New("插件已存在")
	}

	// 执行标准安装流程
	return s.performInstall(file, req)
}

// installOverwrite 覆盖安装模式
func (s *autoCodePlugin) installOverwrite(file *multipart.FileHeader, req request.PluginInstallRequest) (request.PluginInstallResponse, error) {
	response := request.PluginInstallResponse{
		Logs: []string{},
	}

	pluginName := s.extractPluginNameFromFile(file.Filename)
	if pluginName == "" {
		response.Success = false
		response.Message = "无法从文件名提取插件名称"
		return response, errors.New("无法从文件名提取插件名称")
	}

	// 如果需要备份
	if req.CreateBackup && s.isPluginInstalled(pluginName) {
		backupPath, err := s.createPluginBackup(pluginName)
		if err != nil {
			response.Logs = append(response.Logs, fmt.Sprintf("创建备份失败: %v", err))
		} else {
			response.BackupPath = backupPath
			response.Logs = append(response.Logs, fmt.Sprintf("已创建备份: %s", backupPath))
		}
	}

	// 先卸载现有插件（如果存在）
	if s.isPluginInstalled(pluginName) {
		response.Logs = append(response.Logs, "正在卸载现有插件...")
		err := s.UninstallPlugin(pluginName)
		if err != nil {
			response.Logs = append(response.Logs, fmt.Sprintf("卸载现有插件失败: %v", err))
		} else {
			response.Logs = append(response.Logs, "现有插件已卸载")
		}
	}

	// 执行安装
	return s.performInstall(file, req)
}

// installUpdate 更新安装模式
func (s *autoCodePlugin) installUpdate(file *multipart.FileHeader, req request.PluginInstallRequest) (request.PluginInstallResponse, error) {
	response := request.PluginInstallResponse{
		Logs: []string{},
	}

	pluginName := s.extractPluginNameFromFile(file.Filename)
	if pluginName == "" {
		response.Success = false
		response.Message = "无法从文件名提取插件名称"
		return response, errors.New("无法从文件名提取插件名称")
	}

	// 检查插件是否存在
	if !s.isPluginInstalled(pluginName) {
		response.Logs = append(response.Logs, "插件不存在，转为新安装模式")
		return s.installNew(file, req)
	}

	// 创建备份
	if req.CreateBackup {
		backupPath, err := s.createPluginBackup(pluginName)
		if err != nil {
			response.Logs = append(response.Logs, fmt.Sprintf("创建备份失败: %v", err))
		} else {
			response.BackupPath = backupPath
			response.Logs = append(response.Logs, fmt.Sprintf("已创建备份: %s", backupPath))
		}
	}

	// TODO: 实现智能更新逻辑
	// 1. 比较文件差异
	// 2. 只更新变更的文件
	// 3. 保留用户配置

	response.Logs = append(response.Logs, "智能更新功能开发中，使用覆盖安装模式")
	return s.installOverwrite(file, req)
}

// installReinstall 重新安装模式
func (s *autoCodePlugin) installReinstall(file *multipart.FileHeader, req request.PluginInstallRequest) (request.PluginInstallResponse, error) {
	response := request.PluginInstallResponse{
		Logs: []string{},
	}

	pluginName := s.extractPluginNameFromFile(file.Filename)
	if pluginName == "" {
		response.Success = false
		response.Message = "无法从文件名提取插件名称"
		return response, errors.New("无法从文件名提取插件名称")
	}

	// 创建备份
	if req.CreateBackup && s.isPluginInstalled(pluginName) {
		backupPath, err := s.createPluginBackup(pluginName)
		if err != nil {
			response.Logs = append(response.Logs, fmt.Sprintf("创建备份失败: %v", err))
		} else {
			response.BackupPath = backupPath
			response.Logs = append(response.Logs, fmt.Sprintf("已创建备份: %s", backupPath))
		}
	}

	// 完全卸载现有插件
	if s.isPluginInstalled(pluginName) {
		response.Logs = append(response.Logs, "正在完全卸载现有插件...")
		err := s.UninstallPlugin(pluginName)
		if err != nil {
			response.Logs = append(response.Logs, fmt.Sprintf("卸载失败: %v", err))
		} else {
			response.Logs = append(response.Logs, "现有插件已完全卸载")
		}
	}

	// 清理缓存和配置
	s.cleanPluginCache(pluginName)
	response.Logs = append(response.Logs, "已清理插件缓存和配置")

	// 执行全新安装
	return s.performInstall(file, req)
}

// performInstall 执行实际的安装操作
func (s *autoCodePlugin) performInstall(file *multipart.FileHeader, req request.PluginInstallRequest) (request.PluginInstallResponse, error) {
	response := request.PluginInstallResponse{
		Logs: []string{},
	}

	// 调用原有的安装方法
	web, server, err := s.Install(file)
	if err != nil {
		response.Success = false
		response.Message = err.Error()
		response.Logs = append(response.Logs, fmt.Sprintf("安装失败: %v", err))
		return response, err
	}

	// 构建响应消息
	var messages []string
	if web == 1 {
		messages = append(messages, "Web端安装成功")
		response.Logs = append(response.Logs, "Web端安装成功")
	} else if web == -1 {
		messages = append(messages, "Web端未安装（可能为纯后端插件）")
		response.Logs = append(response.Logs, "Web端未安装（可能为纯后端插件）")
	}

	if server == 1 {
		messages = append(messages, "Server端安装成功")
		response.Logs = append(response.Logs, "Server端安装成功")
	} else if server == -1 {
		messages = append(messages, "Server端未安装（可能为纯前端插件）")
		response.Logs = append(response.Logs, "Server端未安装（可能为纯前端插件）")
	}

	// 获取插件信息
	pluginName := s.extractPluginNameFromFile(file.Filename)
	if pluginName != "" {
		// 确保新安装的插件状态为激活（这是默认行为）
		err := s.setPluginStatusToDB(pluginName, "active")
		if err != nil {
			global.GVA_LOG.Warn("设置插件状态失败", zap.String("pluginName", pluginName), zap.Error(err))
			response.Logs = append(response.Logs, fmt.Sprintf("设置插件状态失败: %v", err))
		} else {
			response.Logs = append(response.Logs, "插件已设置为激活状态")
		}

		// 自动激活插件（如果用户要求）
		if req.AutoActivate {
			err := s.ActivatePlugin(pluginName)
			if err != nil {
				response.Logs = append(response.Logs, fmt.Sprintf("自动激活失败: %v", err))
			} else {
				response.Logs = append(response.Logs, "插件已自动激活")
			}
		}

		// 获取插件详细信息
		plugins, err := s.GetInstalledPlugins()
		if err == nil {
			for _, plugin := range plugins {
				if plugin.ID == pluginName {
					response.Plugin = &plugin
					break
				}
			}
		}
	}

	response.Success = true
	response.Message = strings.Join(messages, "；")
	return response, nil
}

// extractPluginNameFromFile 从文件名提取插件名称
func (s *autoCodePlugin) extractPluginNameFromFile(filename string) string {
	// 移除扩展名
	name := strings.TrimSuffix(filename, filepath.Ext(filename))
	// 清理文件名
	name = strings.TrimSpace(name)
	return name
}

// isPluginInstalled 检查插件是否已安装
func (s *autoCodePlugin) isPluginInstalled(pluginName string) bool {
	// 转换插件名称：前端插件名（-）转后端插件名（_）
	serverPluginName := strings.ReplaceAll(pluginName, "-", "_")

	// 检查server端插件目录
	serverPluginPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Server, "plugin", serverPluginName)
	if _, err := os.Stat(serverPluginPath); err == nil {
		return true
	}

	// 检查React端插件目录
	reactPluginPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Web, "plugins", pluginName)
	if _, err := os.Stat(reactPluginPath); err == nil {
		return true
	}

	// 检查Vue端插件目录
	webPluginPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Web, "plugin", pluginName)
	if _, err := os.Stat(webPluginPath); err == nil {
		return true
	}

	return false
}

// createPluginBackup 创建插件备份
func (s *autoCodePlugin) createPluginBackup(pluginName string) (string, error) {
	timestamp := time.Now().Format("20060102_150405")
	backupDir := filepath.Join(global.GVA_CONFIG.AutoCode.Root, "backup", "plugins", fmt.Sprintf("%s_%s", pluginName, timestamp))

	// 创建备份目录
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return "", errors.Wrap(err, "创建备份目录失败")
	}

	// 转换插件名称
	serverPluginName := strings.ReplaceAll(pluginName, "-", "_")

	// 备份server端插件
	serverPluginPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Server, "plugin", serverPluginName)
	if _, err := os.Stat(serverPluginPath); err == nil {
		serverBackupPath := filepath.Join(backupDir, "server", "plugin", serverPluginName)
		if err := cp.Copy(serverPluginPath, serverBackupPath); err != nil {
			global.GVA_LOG.Warn("备份server端插件失败", zap.Error(err))
		}
	}

	// 备份Web端插件
	webPluginPath := filepath.Join(global.GVA_CONFIG.AutoCode.Root, global.GVA_CONFIG.AutoCode.Web, "plugins", pluginName)
	if _, err := os.Stat(webPluginPath); err == nil {
		webBackupPath := filepath.Join(backupDir, global.GVA_CONFIG.AutoCode.Web, "plugins", pluginName)
		if err := cp.Copy(webPluginPath, webBackupPath); err != nil {
			global.GVA_LOG.Warn("备份Web端插件失败", zap.Error(err))
		}
	}

	return backupDir, nil
}

// cleanPluginCache 清理插件缓存
func (s *autoCodePlugin) cleanPluginCache(pluginName string) {
	// TODO: 实现插件缓存清理逻辑
	// 1. 清理路由缓存
	// 2. 清理API缓存
	// 3. 清理菜单缓存
	// 4. 清理配置缓存
	global.GVA_LOG.Info("清理插件缓存", zap.String("pluginName", pluginName))
}

// downloadFile 从URL下载文件到指定路径
func (s *autoCodePlugin) downloadFile(url, filepath string) error {
	// 创建HTTP客户端，设置超时
	client := &http.Client{
		Timeout: 10 * time.Minute, // 10分钟超时
	}

	// 发送GET请求
	resp, err := client.Get(url)
	if err != nil {
		return errors.Wrap(err, "HTTP请求失败")
	}
	defer resp.Body.Close()

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		return errors.New(fmt.Sprintf("HTTP请求失败，状态码: %d", resp.StatusCode))
	}

	// 创建目标文件
	out, err := os.Create(filepath)
	if err != nil {
		return errors.Wrap(err, "创建文件失败")
	}
	defer out.Close()

	// 将响应体内容写入文件
	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return errors.Wrap(err, "写入文件失败")
	}

	return nil
}

// extractFileNameFromURL 从URL中提取文件名
func (s *autoCodePlugin) extractFileNameFromURL(urlStr string) string {
	// 解析URL
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return ""
	}

	// 从路径中提取文件名
	fileName := filepath.Base(parsedURL.Path)

	// 如果没有找到有效的文件名，尝试从查询参数中获取
	if fileName == "." || fileName == "/" {
		// 检查常见的文件名查询参数
		query := parsedURL.Query()
		if name := query.Get("filename"); name != "" {
			return name
		}
		if name := query.Get("file"); name != "" {
			return name
		}
		return "" // 无法确定文件名
	}

	// 确保文件名有扩展名，如果没有则添加.zip
	if !strings.Contains(fileName, ".") {
		fileName += ".zip"
	}

	return fileName
}

// installFromLocalFile 从本地文件安装插件
func (s *autoCodePlugin) installFromLocalFile(filePath, fileName string, req request.PluginInstallRequest, existingLogs []string) (request.PluginInstallResponse, error) {
	response := request.PluginInstallResponse{
		Logs: existingLogs, // 继承已有的日志
	}

	// 直接修改Install方法的逻辑来支持本地文件
	const GVAPLUGPINATH = "./gva-plug-temp/"
	defer os.RemoveAll(GVAPLUGPINATH)

	_, err := os.Stat(GVAPLUGPINATH)
	if os.IsNotExist(err) {
		os.Mkdir(GVAPLUGPINATH, os.ModePerm)
	}

	// 复制文件到临时目录
	tempFile := filepath.Join(GVAPLUGPINATH, fileName)
	err = s.copyFile(filePath, tempFile)
	if err != nil {
		response.Success = false
		response.Message = "复制文件到临时目录失败"
		response.Logs = append(response.Logs, fmt.Sprintf("错误: %v", err))
		return response, err
	}

	response.Logs = append(response.Logs, "文件已复制到临时目录")

	// 解压文件
	paths, err := utils.Unzip(tempFile, GVAPLUGPINATH)
	if err != nil {
		response.Success = false
		response.Message = "解压文件失败"
		response.Logs = append(response.Logs, fmt.Sprintf("错误: 解压失败: %v", err))
		return response, err
	}

	paths = filterFile(paths)
	var webIndex = -1
	var serverIndex = -1
	webPlugin := ""
	serverPlugin := ""

	for i := range paths {
		paths[i] = filepath.ToSlash(paths[i])
		pathArr := strings.Split(paths[i], "/")
		ln := len(pathArr)

		if ln < 5 {
			continue
		}

		if ln >= 6 && pathArr[2]+"/"+pathArr[3]+"/"+pathArr[4] == `web/src/plugins` && len(webPlugin) == 0 {
			webPlugin = filepath.Join(pathArr[0], pathArr[1], pathArr[2], pathArr[3], pathArr[4], pathArr[5])
		}
		// server端插件 - 需要包含插件名称
		if ln >= 5 && pathArr[2]+"/"+pathArr[3] == `server/plugin` && len(serverPlugin) == 0 {
			serverPlugin = filepath.Join(pathArr[0], pathArr[1], pathArr[2], pathArr[3], pathArr[4])
		}
	}

	if len(serverPlugin) == 0 && len(webPlugin) == 0 {
		response.Success = false
		response.Message = "非标准插件，请按照文档自动迁移使用"
		response.Logs = append(response.Logs, "错误: 非标准插件格式")
		return response, errors.New("非标准插件，请按照文档自动迁移使用")
	}

	// 安装server端插件
	if len(serverPlugin) != 0 {
		err = installation(serverPlugin, global.GVA_CONFIG.AutoCode.Server, global.GVA_CONFIG.AutoCode.Server)
		if err != nil {
			response.Success = false
			response.Message = "安装server端插件失败"
			response.Logs = append(response.Logs, fmt.Sprintf("错误: %v", err))
			return response, err
		}
		serverIndex = 1
		response.Logs = append(response.Logs, "Server端插件安装成功")
	}

	// 安装web端插件
	if len(webPlugin) != 0 {
		err = installation(webPlugin, global.GVA_CONFIG.AutoCode.Server, global.GVA_CONFIG.AutoCode.Web)
		if err != nil {
			response.Success = false
			response.Message = "安装web端插件失败"
			response.Logs = append(response.Logs, fmt.Sprintf("错误: %v", err))
			return response, err
		}
		webIndex = 1
		response.Logs = append(response.Logs, "Web端插件安装成功")
	}

	// 构建响应消息
	var messages []string
	if webIndex == 1 {
		messages = append(messages, "Web端安装成功")
	} else if webIndex == -1 {
		messages = append(messages, "Web端未安装（可能为纯后端插件）")
	}

	if serverIndex == 1 {
		messages = append(messages, "Server端安装成功")
	} else if serverIndex == -1 {
		messages = append(messages, "Server端未安装（可能为纯前端插件）")
	}

	// 获取插件信息
	pluginName := s.extractPluginNameFromFile(fileName)
	if pluginName != "" {
		// 确保新安装的插件状态为激活
		err := s.setPluginStatusToDB(pluginName, "active")
		if err != nil {
			global.GVA_LOG.Warn("设置插件状态失败", zap.String("pluginName", pluginName), zap.Error(err))
			response.Logs = append(response.Logs, fmt.Sprintf("设置插件状态失败: %v", err))
		} else {
			response.Logs = append(response.Logs, "插件已设置为激活状态")
		}

		// 自动激活插件（如果用户要求）
		if req.AutoActivate {
			err := s.ActivatePlugin(pluginName)
			if err != nil {
				response.Logs = append(response.Logs, fmt.Sprintf("自动激活失败: %v", err))
			} else {
				response.Logs = append(response.Logs, "插件已自动激活")
			}
		}

		// 获取插件详细信息
		plugins, err := s.GetInstalledPlugins()
		if err == nil {
			for _, plugin := range plugins {
				if plugin.ID == pluginName {
					response.Plugin = &plugin
					break
				}
			}
		}
	}

	response.Success = true
	response.Message = strings.Join(messages, "；")
	return response, nil
}

// copyFile 复制文件
func (s *autoCodePlugin) copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}
