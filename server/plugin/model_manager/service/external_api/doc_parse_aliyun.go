package external_api

import (
	"context"
	"fmt"
	"strings"
	"time"

	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	docmind "github.com/alibabacloud-go/docmind-api-20220711/client"
	"github.com/alibabacloud-go/tea/dara"
)

// AliyunDocMindClient 阿里云「文档智能 · 文档解析（大模型版）」客户端。
//
// 与另外两家不同，这里是 RPC 风格 OpenAPI + AccessKey 签名，必须走官方 SDK
// （签名由 darabonba-openapi 内部完成，不要手搓）。
//
// 注意 SDK v1.4.x 换了配置类型：openapiutil.Config（不是官方示例里的 openapi.Config），
// 官网那份示例代码在当前版本已经编译不过。
//
// 流程：SubmitDocParserJob 拿 Id → QueryDocParserStatus 轮询 →
// 从 OutputFormatResult 里取 markdown 文件 URL 下载。
type AliyunDocMindClient struct {
	AccessKeyID     string
	AccessKeySecret string
	Endpoint        string
	// Enhanced 增强链路（0.04元/页），否则基础链路（0.02元/页）
	Enhanced bool
}

const (
	aliyunDocMindDefaultEndpoint = "docmind-api.cn-hangzhou.aliyuncs.com"
	aliyunDocMindPollInterval    = 3 * time.Second
	aliyunDocMindPollTimeout     = 15 * time.Minute
)

// NewAliyunDocMindClient 构造客户端。APIKey=AccessKeyId，APISecret=AccessKeySecret。
func NewAliyunDocMindClient(cred DocParserCredential) *AliyunDocMindClient {
	endpoint := strings.TrimSpace(cred.BaseURL)
	// BaseUrl 在库里存的是带 scheme 的地址，SDK 只要 host
	endpoint = strings.TrimPrefix(strings.TrimPrefix(endpoint, "https://"), "http://")
	endpoint = strings.TrimRight(endpoint, "/")
	if endpoint == "" {
		endpoint = aliyunDocMindDefaultEndpoint
	}
	return &AliyunDocMindClient{
		AccessKeyID:     cred.APIKey,
		AccessKeySecret: cred.APISecret,
		Endpoint:        endpoint,
		Enhanced:        strings.Contains(cred.ModelName, "enhanced"),
	}
}

func (c *AliyunDocMindClient) ProviderType() string { return ProviderTypeAliyunDocMind }

func (c *AliyunDocMindClient) newClient() (*docmind.Client, error) {
	return docmind.NewClient(&openapiutil.Config{
		AccessKeyId:     dara.String(c.AccessKeyID),
		AccessKeySecret: dara.String(c.AccessKeySecret),
		Endpoint:        dara.String(c.Endpoint),
	})
}

// Parse 提交解析任务并轮询取回 Markdown
func (c *AliyunDocMindClient) Parse(ctx context.Context, fileURL string) (*DocParseResult, error) {
	if strings.TrimSpace(c.AccessKeyID) == "" || strings.TrimSpace(c.AccessKeySecret) == "" {
		return nil, fmt.Errorf("阿里云文档智能未配置 AccessKeyId/AccessKeySecret")
	}

	cli, err := c.newClient()
	if err != nil {
		return nil, fmt.Errorf("初始化阿里云文档智能客户端失败: %v", err)
	}

	jobID, err := c.submit(cli, fileURL)
	if err != nil {
		return nil, err
	}
	return c.poll(ctx, cli, jobID)
}

func (c *AliyunDocMindClient) submit(cli *docmind.Client, fileURL string) (string, error) {
	req := &docmind.SubmitDocParserJobRequest{
		FileUrl:        dara.String(fileURL),
		LlmEnhancement: dara.Bool(true),
		// OutputFormat 指定 markdown，结果才会有整篇 Markdown 文件
		OutputFormat: []*string{dara.String("markdown")},
	}
	if c.Enhanced {
		// 增强链路：VLM 版面理解 + 公式增强
		req.EnhancementMode = dara.String("VLM")
		req.FormulaEnhancement = dara.Bool(true)
	}

	resp, err := cli.SubmitDocParserJob(req)
	if err != nil {
		return "", fmt.Errorf("提交阿里云文档解析任务失败: %v", err)
	}
	// 注意：HTTP 200 且 err==nil 也可能是业务失败（Code 有值、Data 为 nil）
	if resp == nil || resp.Body == nil {
		return "", fmt.Errorf("阿里云文档解析返回空响应")
	}
	if resp.Body.Data == nil || dara.StringValue(resp.Body.Data.Id) == "" {
		return "", fmt.Errorf("阿里云文档解析提交失败: code=%s, message=%s",
			dara.StringValue(resp.Body.Code), dara.StringValue(resp.Body.Message))
	}
	return dara.StringValue(resp.Body.Data.Id), nil
}

func (c *AliyunDocMindClient) poll(ctx context.Context, cli *docmind.Client, jobID string) (*DocParseResult, error) {
	deadline := time.Now().Add(aliyunDocMindPollTimeout)
	ticker := time.NewTicker(aliyunDocMindPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}

		resp, err := cli.QueryDocParserStatus(&docmind.QueryDocParserStatusRequest{
			Id: dara.String(jobID),
		})
		if err != nil {
			return nil, fmt.Errorf("查询阿里云文档解析状态失败: %v", err)
		}
		if resp == nil || resp.Body == nil || resp.Body.Data == nil {
			return nil, fmt.Errorf("阿里云文档解析状态查询返回空: code=%s",
				func() string {
					if resp != nil && resp.Body != nil {
						return dara.StringValue(resp.Body.Code)
					}
					return ""
				}())
		}

		data := resp.Body.Data
		// 文档把状态写成 Init/Processing/success/Fail，大小写不一致，
		// 一律小写比较；遇到没见过的值原样报出来而不是当成成功。
		switch status := strings.ToLower(dara.StringValue(data.Status)); status {
		case "success":
			return c.fetchResult(ctx, data)
		case "fail", "failed":
			return nil, fmt.Errorf("阿里云文档解析失败: %s", dara.StringValue(resp.Body.Message))
		case "init", "processing", "":
			// 继续等
		default:
			return nil, fmt.Errorf("阿里云文档解析返回未知状态: %q", dara.StringValue(data.Status))
		}

		if time.Now().After(deadline) {
			return nil, fmt.Errorf("阿里云文档解析轮询超时(%s)，job=%s", aliyunDocMindPollTimeout, jobID)
		}
	}
}

// fetchResult 从 OutputFormatResult 中找到 markdown 产物并下载
func (c *AliyunDocMindClient) fetchResult(ctx context.Context, data *docmind.QueryDocParserStatusResponseBodyData) (*DocParseResult, error) {
	var mdURL string
	pages := 0
	for _, r := range data.OutputFormatResult {
		if r == nil {
			continue
		}
		// 响应里 OutputType 的取值文档前后不一致，大小写不敏感匹配
		if strings.EqualFold(dara.StringValue(r.OutputType), "markdown") {
			mdURL = dara.StringValue(r.OutputFileUrl)
			if n := len(r.Pages); n > pages {
				pages = n
			}
		}
	}
	if mdURL == "" {
		return nil, fmt.Errorf("阿里云文档解析结果中未找到 markdown 产物（请确认提交时带了 OutputFormat=markdown）")
	}

	content, err := downloadForParse(ctx, mdURL)
	if err != nil {
		return nil, fmt.Errorf("下载阿里云解析结果失败: %v", err)
	}
	md := strings.TrimSpace(string(content))
	if md == "" {
		return nil, fmt.Errorf("阿里云文档解析返回空内容")
	}

	if pages == 0 {
		// 兜底：PageCountEstimate 是「当前处理到第几页」的游标，
		// 解析完成时可近似当作总页数，但只在拿不到 Pages 时才用。
		pages = int(dara.Int32Value(data.PageCountEstimate))
	}
	if pages <= 0 {
		pages = 1
	}

	return &DocParseResult{
		Markdown:      md,
		NumPages:      pages,
		BillablePages: pages,
	}, nil
}
