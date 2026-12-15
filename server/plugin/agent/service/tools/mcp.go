package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/cloudwego/eino-ext/components/tool/mcp"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/invopop/jsonschema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mcpModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/mcp/model"
	mcpService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/mcp/service"
	pluginutils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	mcp2 "github.com/mark3labs/mcp-go/mcp"
	"go.uber.org/zap"
)

// sanitizeMCPToolName 清理MCP工具名称，确保符合OpenAI API要求 (^[a-zA-Z0-9_-]+$)
func sanitizeMCPToolName(name string) string {
	// 1. 替换空格为下划线
	name = strings.ReplaceAll(name, " ", "_")

	// 2. 移除所有不符合要求的字符，只保留字母、数字、下划线和连字符
	reg := regexp.MustCompile(`[^a-zA-Z0-9_-]`)
	name = reg.ReplaceAllString(name, "")

	// 3. 确保名称不为空，如果为空则使用默认值
	if name == "" {
		name = "mcp_tool"
	}

	// 4. 确保长度不超过64个字符
	if len(name) > 60 { // 留4个字符给后缀
		name = name[:60]
	}

	return name
}

// isValidToolName 检查工具名称是否符合OpenAI API要求
func isValidToolName(name string) bool {
	// 检查是否只包含字母、数字、下划线和连字符
	reg := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	return reg.MatchString(name) && len(name) <= 64 && len(name) > 0
}

func CreateMCPTools(ctx context.Context, mcpIDs []uint) (toollist []tool.BaseTool, err error) {
	mcpServers, err := mcpService.McpServer.GetMcpServerListByIDs(ctx, mcpIDs)
	if err != nil {
		return nil, fmt.Errorf("获取MCP列表失败: %w", err)
	}
	if len(mcpServers) == 0 {
		return nil, nil // 找不到实体，也认为没有这个工具
	}

	serverErrors := make([]string, 0)
	for _, mcpServer := range mcpServers {
		var mcpClient *client.Client
		var err error
		serverName := formatMCPServerName(mcpServer)

		if mcpServer.EndpointUrl == nil || strings.TrimSpace(*mcpServer.EndpointUrl) == "" {
			errMsg := fmt.Sprintf("MCP服务 %s 缺少 endpointUrl", serverName)
			serverErrors = append(serverErrors, errMsg)
			global.GVA_LOG.Warn(errMsg, zap.Uint("mcpServerID", mcpServer.ID))
			continue
		}
		parsedEndpoint, parseErr := pluginutils.ParsePublicHTTPURL(*mcpServer.EndpointUrl)
		if parseErr != nil {
			errMsg := fmt.Sprintf("MCP服务 %s endpoint 不安全: %v", serverName, parseErr)
			serverErrors = append(serverErrors, errMsg)
			global.GVA_LOG.Warn("拒绝不安全的MCP endpoint", zap.Uint("mcpServerID", mcpServer.ID), zap.Error(parseErr))
			continue
		}
		endpointURL := parsedEndpoint.String()
		safeHTTPClient := pluginutils.NewSafePublicHTTPClient(30 * time.Second)

		// 根据连接类型选择不同的客户端
		switch mcpServer.ConnectionType {

		case mcpModel.ConnectionTypeSSE:
			// 准备SSE客户端选项
			sseOptions := []transport.ClientOption{transport.WithHTTPClient(safeHTTPClient)}
			// 检查是否有请求头需要添加
			if mcpServer.Headers != nil {
				var headers map[string]string
				if err := json.Unmarshal(mcpServer.Headers, &headers); err == nil && len(headers) > 0 {
					sseOptions = append(sseOptions, transport.WithHeaders(headers))
				}
			}
			mcpClient, err = client.NewSSEMCPClient(endpointURL, sseOptions...)
		case mcpModel.ConnectionTypeStreamableHTTP:
			// 流式HTTP连接 - 支持请求头
			httpOptions := []transport.StreamableHTTPCOption{
				transport.WithHTTPBasicClient(safeHTTPClient),
				transport.WithHTTPTimeout(30 * time.Second),
			}
			// 检查是否有请求头需要添加
			if mcpServer.Headers != nil {
				var headers map[string]string
				if err := json.Unmarshal(mcpServer.Headers, &headers); err == nil && len(headers) > 0 {
					httpOptions = append(httpOptions, transport.WithHTTPHeaders(headers))
				}
			}
			mcpClient, err = client.NewStreamableHttpClient(endpointURL, httpOptions...)
		default:
			// 默认使用SSE连接
			sseOptions := []transport.ClientOption{transport.WithHTTPClient(safeHTTPClient)}
			// 检查是否有请求头需要添加
			if mcpServer.Headers != nil {
				var headers map[string]string
				if err := json.Unmarshal(mcpServer.Headers, &headers); err == nil && len(headers) > 0 {
					sseOptions = append(sseOptions, transport.WithHeaders(headers))
				}
			}
			mcpClient, err = client.NewSSEMCPClient(endpointURL, sseOptions...)
		}

		if err != nil {
			errMsg := fmt.Sprintf("创建MCP客户端失败(%s): %v", serverName, err)
			serverErrors = append(serverErrors, errMsg)
			global.GVA_LOG.Warn("创建MCP客户端失败", zap.Uint("mcpServerID", mcpServer.ID), zap.String("serverName", serverName), zap.Error(err))
			continue
		}

		// 启动客户端传输层
		if err = mcpClient.Start(ctx); err != nil {
			mcpClient.Close()
			errMsg := fmt.Sprintf("启动MCP客户端失败(%s): %v", serverName, err)
			serverErrors = append(serverErrors, errMsg)
			global.GVA_LOG.Warn("启动MCP客户端失败", zap.Uint("mcpServerID", mcpServer.ID), zap.String("serverName", serverName), zap.Error(err))
			continue
		}

		initRequest := mcp2.InitializeRequest{}
		initRequest.Params.ProtocolVersion = mcp2.LATEST_PROTOCOL_VERSION
		initRequest.Params.ClientInfo = mcp2.Implementation{
			Name: serverName,
		}
		_, err = mcpClient.Initialize(ctx, initRequest)
		if err != nil {
			mcpClient.Close()
			errMsg := fmt.Sprintf("初始化MCP客户端失败(%s): %v", serverName, err)
			serverErrors = append(serverErrors, errMsg)
			global.GVA_LOG.Warn("初始化MCP客户端失败", zap.Uint("mcpServerID", mcpServer.ID), zap.String("serverName", serverName), zap.Error(err))
			continue
		}

		// 首先获取所有工具列表，然后处理工具名称
		allMcpTools, err := mcp.GetTools(ctx, &mcp.Config{
			Cli: mcpClient,
		})
		if err != nil {
			mcpClient.Close()
			errMsg := fmt.Sprintf("获取MCP工具列表失败(%s): %v", serverName, err)
			serverErrors = append(serverErrors, errMsg)
			global.GVA_LOG.Warn("获取MCP工具列表失败", zap.Uint("mcpServerID", mcpServer.ID), zap.String("serverName", serverName), zap.Error(err))
			continue
		}

		// 处理工具名称，建立原始名称到清理后名称的映射
		var validToolNames []string
		nameMapping := make(map[string]string) // 清理后名称 -> 原始名称

		for _, mcpTool := range allMcpTools {
			toolInfo, err := mcpTool.Info(ctx)
			if err != nil {
				continue // 跳过无法获取信息的工具
			}

			originalName := toolInfo.Name

			// 检查工具名称是否已经符合要求
			if isValidToolName(originalName) {
				validToolNames = append(validToolNames, originalName)
				nameMapping[originalName] = originalName
			} else {
				// 尝试清理工具名称
				cleanedName := sanitizeMCPToolName(originalName)

				// 检查清理后的名称是否有效且不重复
				if isValidToolName(cleanedName) {
					// 检查是否有重复的清理后名称
					if _, exists := nameMapping[cleanedName]; exists {
						// 有重复，添加后缀
						counter := 1
						newCleanedName := fmt.Sprintf("%s_%d", cleanedName, counter)
						for _, exists := nameMapping[newCleanedName]; exists; {
							counter++
							newCleanedName = fmt.Sprintf("%s_%d", cleanedName, counter)
						}
						cleanedName = newCleanedName
					}

					validToolNames = append(validToolNames, originalName)
					nameMapping[cleanedName] = originalName
				} else {
					// 清理后仍然不符合要求，跳过
				}
			}
		}

		// 如果有符合要求的工具，获取这些工具
		if len(validToolNames) == 0 {
			mcpClient.Close()
			errMsg := fmt.Sprintf("MCP服务 %s 未返回可用工具", serverName)
			serverErrors = append(serverErrors, errMsg)
			global.GVA_LOG.Warn(errMsg, zap.Uint("mcpServerID", mcpServer.ID))
			continue
		}

		mcpTools, err := mcp.GetTools(ctx, &mcp.Config{
			Cli:          mcpClient,
			ToolNameList: validToolNames, // 使用原始名称获取工具
		})
		if err != nil {
			mcpClient.Close()
			errMsg := fmt.Sprintf("获取过滤后的MCP工具列表失败(%s): %v", serverName, err)
			serverErrors = append(serverErrors, errMsg)
			global.GVA_LOG.Warn("获取过滤后的MCP工具列表失败", zap.Uint("mcpServerID", mcpServer.ID), zap.String("serverName", serverName), zap.Error(err))
			continue
		}

		serverToolCount := 0
		// 为每个工具创建包装器
		for _, mcpTool := range mcpTools {
			toolInfo, err := mcpTool.Info(ctx)
			if err != nil {
				continue // 跳过无法获取信息的工具
			}

			originalName := toolInfo.Name
			var cleanedName string

			// 从映射中找到清理后的名称
			for cleaned, original := range nameMapping {
				if original == originalName {
					cleanedName = cleaned
					break
				}
			}

			// 如果没有找到映射，说明这个工具名称本身就符合要求
			if cleanedName == "" {
				cleanedName = originalName
			}

			// 创建包装器
			wrapper := &MCPToolWrapper{
				originalTool: mcpTool,
				cleanedName:  cleanedName,
				originalName: originalName,
				mcpClient:    mcpClient,
			}

			toollist = append(toollist, wrapper)
			serverToolCount++
		}

		if serverToolCount == 0 {
			mcpClient.Close()
			errMsg := fmt.Sprintf("MCP服务 %s 没有可包装的工具", serverName)
			serverErrors = append(serverErrors, errMsg)
			global.GVA_LOG.Warn(errMsg, zap.Uint("mcpServerID", mcpServer.ID))
		}
	}

	if len(toollist) == 0 && len(serverErrors) > 0 {
		return nil, fmt.Errorf("所有MCP服务均不可用: %s", strings.Join(serverErrors, "; "))
	}
	return toollist, nil
}

func formatMCPServerName(server mcpModel.McpServer) string {
	if server.Name != nil && strings.TrimSpace(*server.Name) != "" {
		return strings.TrimSpace(*server.Name)
	}
	return fmt.Sprintf("mcp-server-%d", server.ID)
}

// CleanupTools 释放工具运行期间持有的外部连接。
func CleanupTools(toolList []tool.BaseTool) {
	if len(toolList) == 0 {
		return
	}

	closedClients := make(map[*client.Client]struct{})
	for _, item := range toolList {
		wrapper, ok := item.(*MCPToolWrapper)
		if !ok || wrapper.mcpClient == nil {
			continue
		}
		if _, exists := closedClients[wrapper.mcpClient]; exists {
			continue
		}
		closedClients[wrapper.mcpClient] = struct{}{}
		wrapper.mcpClient.Close()
	}
}

// MCPToolWrapper 包装外部MCP工具，确保名称符合要求
type MCPToolWrapper struct {
	originalTool tool.BaseTool
	cleanedName  string
	originalName string
	mcpClient    *client.Client
}

func (w *MCPToolWrapper) Info(ctx context.Context) (*schema.ToolInfo, error) {
	info, err := w.originalTool.Info(ctx)
	if err != nil {
		return nil, err
	}

	// 使用清理后的名称
	info.Name = w.cleanedName

	// Schema修复现在在上层agent_builder.FixToolSchemas中处理
	return info, nil
}

func (w *MCPToolWrapper) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	// 这里需要特殊处理：使用原始名称调用MCP服务器
	if w.mcpClient != nil {
		// 解析参数
		var params map[string]interface{}
		if err := json.Unmarshal([]byte(argumentsInJSON), &params); err != nil {
			return "", fmt.Errorf("解析参数失败: %w", err)
		}

		// 构建MCP调用请求，使用原始名称
		request := mcp2.CallToolRequest{}
		request.Params.Name = w.originalName // 使用原始名称
		request.Params.Arguments = params

		// 直接调用MCP服务器
		result, err := w.mcpClient.CallTool(ctx, request)
		if err != nil {
			return "", fmt.Errorf("MCP工具调用失败: %w", err)
		}

		// 处理返回结果
		if len(result.Content) == 0 {
			return "", nil
		}

		// 简单地返回第一个内容项的文本
		if textContent, ok := result.Content[0].(mcp2.TextContent); ok {
			return textContent.Text, nil
		}

		// 如果不是文本内容，尝试序列化
		contentBytes, err := json.Marshal(result.Content[0])
		if err != nil {
			return "", fmt.Errorf("序列化MCP响应失败: %w", err)
		}
		return string(contentBytes), nil
	}

	// 回退到原始工具调用
	if invokableTool, ok := w.originalTool.(tool.InvokableTool); ok {
		return invokableTool.InvokableRun(ctx, argumentsInJSON, opts...)
	}
	return "", fmt.Errorf("工具不支持InvokableRun方法")
}

// 实现 tool.BaseTool 接口的其他方法
func (w *MCPToolWrapper) Run(ctx context.Context, input any, opts ...tool.Option) (any, error) {
	if runnableTool, ok := w.originalTool.(interface {
		Run(ctx context.Context, input any, opts ...tool.Option) (any, error)
	}); ok {
		return runnableTool.Run(ctx, input, opts...)
	}
	return nil, fmt.Errorf("工具不支持Run方法")
}

// EmptyObjectParamsOneOf 自定义实现，强制返回包含properties的空object schema
type EmptyObjectParamsOneOf struct{}

func (e *EmptyObjectParamsOneOf) ToJSONSchema() (*jsonschema.Schema, error) {
	// 直接返回手动构造的schema，确保包含properties字段
	return &jsonschema.Schema{
		Type:       "object",
		Properties: jsonschema.NewProperties(), // 空的properties map
	}, nil
}

// 实现MarshalJSON来确保正确的JSON序列化
func (e *EmptyObjectParamsOneOf) MarshalJSON() ([]byte, error) {
	// 直接返回包含properties字段的JSON字符串
	return []byte(`{"type":"object","properties":{}}`), nil
}
