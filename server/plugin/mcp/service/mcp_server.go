package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	mcpp "github.com/cloudwego/eino-ext/components/tool/mcp"
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/mcp/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/mcp/model/request"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	pluginutils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var McpServer = new(MCP)

type MCP struct{}

// checkMcpPermission 检查MCP服务的权限
func (s *MCP) checkMcpPermission(c *gin.Context, mcpOrgID *uint, requireWrite bool) bool {
	return orgService.Service.Organizational.CheckResourcePermission(c, mcpOrgID, requireWrite)
}

// CreateMcpServer 创建服务配置记录
func (s *MCP) CreateMcpServer(c *gin.Context, req *request.CreateMcpServerRequest) (err error) {
	// 检查必要字段是否为空
	if req.EndpointUrl == "" {
		return fmt.Errorf("endpoint_url is required")
	}
	if req.Name == "" {
		return fmt.Errorf("name is required")
	}
	if req.ConnectionType == "" {
		return fmt.Errorf("connectionType is required")
	}

	connectionType, err := model.ParseConnectionType(req.ConnectionType)
	if err != nil {
		return fmt.Errorf("invalid connection type: %w", err)
	}

	tools, err := s.GetMcpServerToolsList(c, req.EndpointUrl, req.Name, connectionType, req.Headers)
	if err != nil {
		return fmt.Errorf("failed to get tools: %w", err)
	}

	// 创建服务配置记录
	now := time.Now()
	orgID := sys_utils.GetOrgId(c)
	userID := sys_utils.GetUserID(c)

	mcp := &model.McpServer{
		Name:               &req.Name,
		Avatar:             req.Avatar,
		EndpointUrl:        &req.EndpointUrl,
		Description:        req.Description,
		Type:               &req.Type,
		Status:             1,
		OrgID:              &orgID,
		ToolsList:          tools,
		ToolsListUpdatedAt: &now,
		ConnectionType:     connectionType,
		Headers:            req.Headers,
		VisibilityScope:    normalizeMcpVisibility(req.VisibilityScope),
		RiskLevel:          normalizeMcpRiskLevel(req.RiskLevel),
		CreatedBy:          userID,
		UsageCount:         0,
	}
	err = global.GVA_DB.Create(mcp).Error
	if err != nil {
		return fmt.Errorf("failed to create mcp server: %w", err)
	}
	return nil
}

// DeleteMcpServer 删除服务配置记录
func (s *MCP) DeleteMcpServer(c *gin.Context, ID string) (err error) {
	// 先查询记录以检查权限
	var mcpServer model.McpServer
	if err := global.GVA_DB.First(&mcpServer, ID).Error; err != nil {
		return err
	}

	if !orgService.Service.Organizational.CanManageOwnedResource(c, mcpServer.OrgID, mcpServer.CreatedBy) {
		return errors.New("无操作权限")
	}

	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.McpServer{}).Where("id = ?", ID).Update("deleted_by", sys_utils.GetUserID(c)).Error; err != nil {
			return err
		}
		if err = tx.Delete(&model.McpServer{}, "id = ?", ID).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

// DeleteMcpServerByIds 批量删除服务配置记录
func (s *MCP) DeleteMcpServerByIds(c *gin.Context, IDs []string) (err error) {
	// 检查所有记录的权限
	var mcpServers []model.McpServer
	if err := global.GVA_DB.Where("id in ?", IDs).Find(&mcpServers).Error; err != nil {
		return err
	}

	for _, server := range mcpServers {
		if !orgService.Service.Organizational.CanManageOwnedResource(c, server.OrgID, server.CreatedBy) {
			return errors.New("无操作权限")
		}
	}

	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.McpServer{}).Where("id in ?", IDs).Update("deleted_by", sys_utils.GetUserID(c)).Error; err != nil {
			return err
		}
		if err := tx.Where("id in ?", IDs).Delete(&model.McpServer{}).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

// UpdateMcpServer 更新服务配置记录
func (s *MCP) UpdateMcpServer(c *gin.Context, req request.UpdateMcpServerRequest) (err error) {
	// 获取当前记录
	var mcpServer model.McpServer
	if err := global.GVA_DB.First(&mcpServer, req.ID).Error; err != nil {
		return err
	}

	if !orgService.Service.Organizational.CanManageOwnedResource(c, mcpServer.OrgID, mcpServer.CreatedBy) {
		return errors.New("无操作权限")
	}

	if req.EndpointUrl != nil && *req.EndpointUrl == "" {
		return fmt.Errorf("endpoint_url cannot be empty")
	}

	// 准备更新字段
	var updates = model.McpServer{}

	if req.Name != nil {
		updates.Name = req.Name
	}
	if req.Description != nil {
		updates.Description = req.Description
	}
	if req.Avatar != nil {
		updates.Avatar = req.Avatar
	}
	if req.Type != nil {
		updates.Type = req.Type
	}
	if req.ConnectionType != nil {
		connectionType, err := model.ParseConnectionType(*req.ConnectionType)
		if err != nil {
			return fmt.Errorf("invalid connection type: %w", err)
		}
		updates.ConnectionType = connectionType
	}
	if req.Headers != nil {
		updates.Headers = *req.Headers
	}
	if req.VisibilityScope != nil {
		updates.VisibilityScope = normalizeMcpVisibility(*req.VisibilityScope)
	}
	if req.RiskLevel != nil {
		updates.RiskLevel = normalizeMcpRiskLevel(*req.RiskLevel)
	}

	if req.EndpointUrl != nil {
		updates.EndpointUrl = req.EndpointUrl
		// 检查Name字段是否为nil
		if req.Name == nil {
			return fmt.Errorf("name is required when updating endpoint_url")
		}

		// 获取连接类型和请求头
		connectionType := mcpServer.ConnectionType
		if req.ConnectionType != nil {
			connectionType, err = model.ParseConnectionType(*req.ConnectionType)
			if err != nil {
				return fmt.Errorf("invalid connection type: %w", err)
			}
		}

		headers := mcpServer.Headers
		if req.Headers != nil {
			headers = *req.Headers
		}

		updates.ToolsList, err = s.GetMcpServerToolsList(c, *req.EndpointUrl, *req.Name, connectionType, headers)
		if err != nil {
			updates.ToolsList = nil
			updates.ToolsListUpdatedAt = nil
			updates.Status = 2
			updates.UsageCount = 0
			global.GVA_DB.Model(&model.McpServer{}).Where("id = ?", req.ID).Updates(updates)
			return fmt.Errorf("failed to get tools: %w", err)
		}
	}

	err = global.GVA_DB.Model(&model.McpServer{}).Where("id = ?", req.ID).Updates(updates).Error
	return err
}

// GetMcpServer 根据ID获取服务配置记录
func (s *MCP) GetMcpServer(c *gin.Context, ID string) (MCP model.McpServer, err error) {
	err = global.GVA_DB.Where("id = ?", ID).First(&MCP).Error
	if err != nil {
		return model.McpServer{}, err
	}

	if !orgService.Service.Organizational.CanViewOwnedResource(c, MCP.OrgID, MCP.CreatedBy, MCP.VisibilityScope) {
		return model.McpServer{}, errors.New("无操作权限")
	}

	s.applyDetailVisibility(c, &MCP)
	return MCP, err
}

// applyDetailVisibility 详情可见性=管理权限：非创建者/超管的团队共享连接器只下发「名片」
// (名称/描述/状态/风险等级/使用次数)，连接配置(EndpointUrl/Headers)与工具清单裁剪掉。
// 会话运行时按 ID 直查库(GetMcpServerListByIDs)，裁剪不影响连接器实际调用。
func (s *MCP) applyDetailVisibility(c *gin.Context, server *model.McpServer) {
	server.CanManage = orgService.Service.Organizational.CanManageOwnedResource(c, server.OrgID, server.CreatedBy)
	if !server.CanManage {
		server.EndpointUrl = nil
		server.Headers = nil
		server.ToolsList = nil
	}
}

func (s *MCP) GetMcpServerListByIDs(ctx context.Context, IDs []uint) (list []model.McpServer, err error) {
	err = global.GVA_DB.Where("id IN ?", IDs).Find(&list).Error
	return
}

// GetMcpServerInfoList 分页获取服务配置记录
func (s *MCP) GetMcpServerInfoList(c *gin.Context, info request.McpServerSearch) (list []model.McpServer, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)

	// 创建db
	db := global.GVA_DB.Model(&model.McpServer{})

	// 权限过滤
	db = orgService.Service.Organizational.ApplyOwnedResourceFilter(db, c, "org_id", "created_by", "visibility_scope")

	// 条件搜索
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}

	if info.ID != 0 {
		db = db.Where("id = ?", info.ID)
	}
	if info.Name != nil {
		db = db.Where("name LIKE ?", "%"+*info.Name+"%")
	}
	if info.Status != nil {
		db = db.Where("status = ?", *info.Status)
	}
	if info.Type != nil && *info.Type != "" {
		db = db.Where("type = ?", *info.Type)
	}
	if info.Description != nil {
		db = db.Where("description LIKE ?", "%"+*info.Description+"%")
	}
	if info.ConnectionType != nil && *info.ConnectionType != "" {
		db = db.Where("connection_type = ?", *info.ConnectionType)
	}

	err = db.Count(&total).Error
	if err != nil {
		return
	}
	if limit != 0 {
		db = db.Order("created_at DESC").Limit(limit).Offset(offset)
	}
	err = db.Find(&list).Error

	// 非管理权限下隐藏敏感连接信息与工具清单(详情可见性=管理权限)
	for i := range list {
		s.applyDetailVisibility(c, &list[i])
	}

	return
}

// RefreshMcpServer 刷新服务配置记录
func (s *MCP) RefreshMcpServer(c *gin.Context, ID string) (err error) {
	// 获取当前记录
	var mcpServer model.McpServer
	if err := global.GVA_DB.First(&mcpServer, ID).Error; err != nil {
		return err
	}

	if !orgService.Service.Organizational.CanManageOwnedResource(c, mcpServer.OrgID, mcpServer.CreatedBy) {
		return errors.New("无操作权限")
	}

	// 拉取并序列化工具列表。不能直接 json.Marshal(mcpp.GetTools 的结果)——
	// eino 的 tool.BaseTool 是无导出字段的接口实现，序列化出来是 [{},{}]，
	// 必须走 GetMcpServerToolsList 提取 name/description/parameters。
	toolsJSON, err := s.GetMcpServerToolsList(c, *mcpServer.EndpointUrl, *mcpServer.Name, mcpServer.ConnectionType, mcpServer.Headers)
	if err != nil {
		mcpServer.Status = 2
		mcpServer.ToolsList = nil
		mcpServer.ToolsListUpdatedAt = nil
		global.GVA_DB.Model(&model.McpServer{}).Where("id = ?", ID).Updates(mcpServer)
		return fmt.Errorf("failed to get tools: %w", err)
	}
	now := time.Now()
	mcpServer.ToolsList = toolsJSON
	mcpServer.ToolsListUpdatedAt = &now
	mcpServer.Status = 1
	// 更新服务配置记录
	err = global.GVA_DB.Model(&model.McpServer{}).Where("id = ?", ID).Updates(mcpServer).Error
	return err
}

// GetAllMCPType 获取所有mcp类型
func (s *MCP) GetAllMCPType(c *gin.Context) (toolTypes []string, err error) {
	db := global.GVA_DB.Model(&model.McpServer{})

	// 权限过滤
	db = orgService.Service.Organizational.ApplyOwnedResourceFilter(db, c, "org_id", "created_by", "visibility_scope")

	err = db.Distinct("type").Where("type IS NOT NULL").Pluck("type", &toolTypes).Error
	if err != nil {
		return nil, err
	}
	return toolTypes, nil
}

func normalizeMcpVisibility(scope string) string {
	switch scope {
	case orgService.ResourceVisibilityPrivate:
		return orgService.ResourceVisibilityPrivate
	case orgService.ResourceVisibilityOrganization:
		return orgService.ResourceVisibilityOrganization
	default:
		return orgService.ResourceVisibilityOrganization
	}
}

func normalizeMcpRiskLevel(level string) string {
	switch strings.ToLower(level) {
	case "low", "medium", "high":
		return strings.ToLower(level)
	default:
		return "medium"
	}
}

func (s *MCP) GetMcpServerToolsList(c *gin.Context, url string, name string, connectionType model.ConnectionType, headers datatypes.JSON) (tools datatypes.JSON, err error) {
	parsedURL, err := pluginutils.ParsePublicHTTPURL(url)
	if err != nil {
		return nil, fmt.Errorf("MCP endpoint 不安全: %w", err)
	}

	// 初始化 MCP 客户端
	cli, err := s.initMcpClient(c, parsedURL.String(), name, connectionType, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to create MCP client: %w", err)
	}
	defer cli.Close()

	// 获取工具列表
	toolsList, err := mcpp.GetTools(c, &mcpp.Config{Cli: cli})
	if err != nil {
		return nil, fmt.Errorf("failed to get tools: %w", err)
	}

	// 创建可序列化的工具信息切片
	type SerializableTool struct {
		Name        string          `json:"name"`
		Description string          `json:"description"`
		Parameters  json.RawMessage `json:"parameters,omitempty"`
	}

	serializableTools := make([]SerializableTool, 0, len(toolsList))

	// 处理每个工具，提取必要信息并准备序列化
	for _, tool := range toolsList {
		// 获取工具信息
		toolInfo, err := tool.Info(c)
		if err != nil {
			continue // 跳过无法获取信息的工具
		}

		// 序列化参数模式
		var parameters json.RawMessage
		if toolInfo.ParamsOneOf != nil {
			paramsBytes, err := json.Marshal(toolInfo.ParamsOneOf)
			if err == nil {
				parameters = paramsBytes
			}
		}

		// 添加到可序列化工具列表
		serializableTools = append(serializableTools, SerializableTool{
			Name:        toolInfo.Name,
			Description: toolInfo.Desc,
			Parameters:  parameters,
		})
	}

	// 将工具列表转换为 JSON
	tools, err = json.Marshal(serializableTools)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal tools: %w", err)
	}

	return tools, nil
}

// initMcpClient 根据连接类型初始化 MCP 客户端
func (s *MCP) initMcpClient(c *gin.Context, url string, name string, connectionType model.ConnectionType, headers datatypes.JSON) (*client.Client, error) {
	parsedURL, err := pluginutils.ParsePublicHTTPURL(url)
	if err != nil {
		return nil, fmt.Errorf("MCP endpoint 不安全: %w", err)
	}
	url = parsedURL.String()

	ctx := c.Request.Context()
	var mcpClient *client.Client
	safeHTTPClient := pluginutils.NewSafePublicHTTPClient(30 * time.Second)

	// 自定义请求头(鉴权 token 等)：配置存的是 JSON 对象，解析后随连接下发
	headerMap := map[string]string{}
	if len(headers) > 0 {
		_ = json.Unmarshal(headers, &headerMap)
	}

	// 根据连接类型选择不同的客户端
	switch connectionType {
	case model.ConnectionTypeSSE:
		// 使用 SSE 传输
		sseOpts := []transport.ClientOption{transport.WithHTTPClient(safeHTTPClient)}
		if len(headerMap) > 0 {
			sseOpts = append(sseOpts, transport.WithHeaders(headerMap))
		}
		mcpClient, err = client.NewSSEMCPClient(url, sseOpts...)
		if err != nil {
			return nil, fmt.Errorf("failed to create SSE MCP client: %w", err)
		}

	case model.ConnectionTypeStreamableHTTP:
		// 使用流式HTTP传输
		httpOpts := []transport.StreamableHTTPCOption{
			transport.WithHTTPBasicClient(safeHTTPClient),
			transport.WithHTTPTimeout(30 * time.Second),
		}
		if len(headerMap) > 0 {
			httpOpts = append(httpOpts, transport.WithHTTPHeaders(headerMap))
		}
		mcpClient, err = client.NewStreamableHttpClient(url, httpOpts...)
		if err != nil {
			return nil, fmt.Errorf("failed to create streamable HTTP client: %w", err)
		}

	default:
		return nil, fmt.Errorf("unsupported connection type: %s", connectionType)
	}

	// 启动客户端
	err = mcpClient.Start(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to start MCP client: %w", err)
	}

	// 初始化客户端
	initRequest := mcp.InitializeRequest{}
	initRequest.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initRequest.Params.ClientInfo = mcp.Implementation{
		Name: name,
	}

	_, err = mcpClient.Initialize(ctx, initRequest)
	if err != nil {
		mcpClient.Close()
		return nil, fmt.Errorf("failed to initialize MCP client: %w", err)
	}

	return mcpClient, nil
}
