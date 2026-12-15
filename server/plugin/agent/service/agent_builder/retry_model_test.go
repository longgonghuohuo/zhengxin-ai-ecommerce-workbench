package agent_builder

import (
	"context"
	"errors"
	"testing"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

func init() {
	// 单测环境未启动框架，GVA_LOG 为 nil；退避重试里会打日志，给个 no-op 防 nil panic。
	if global.GVA_LOG == nil {
		global.GVA_LOG = zap.NewNop()
	}
}

// fakeModel 前 failsLeft 次返回 429，之后成功；记录调用次数。
type fakeModel struct {
	failsLeft int
	calls     int
	err       error // 自定义错误(默认 429)
}

func (f *fakeModel) errToReturn() error {
	if f.err != nil {
		return f.err
	}
	return errors.New("error, status code: 429, status: 429 Too Many Requests, message: System protection triggered by request burst")
}

func (f *fakeModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	f.calls++
	if f.failsLeft > 0 {
		f.failsLeft--
		return nil, f.errToReturn()
	}
	return &schema.Message{Role: schema.Assistant, Content: "ok"}, nil
}

func (f *fakeModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	f.calls++
	if f.failsLeft > 0 {
		f.failsLeft--
		return nil, f.errToReturn()
	}
	sr, sw := schema.Pipe[*schema.Message](1)
	sw.Send(&schema.Message{Role: schema.Assistant, Content: "ok"}, nil)
	sw.Close()
	return sr, nil
}

func (f *fakeModel) WithTools(tools []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	return f, nil
}

func TestRetry429ThenSucceed(t *testing.T) {
	f := &fakeModel{failsLeft: 2} // 前2次429，第3次成功
	out, err := WrapRetry(f).Generate(context.Background(), nil)
	if err != nil {
		t.Fatalf("期望重试后成功，却报错: %v", err)
	}
	if out == nil || out.Content != "ok" {
		t.Fatalf("期望返回 ok，实际: %+v", out)
	}
	if f.calls != 3 {
		t.Fatalf("期望共调用3次(2次失败+1次成功)，实际 %d", f.calls)
	}
}

func TestRetryStream429ThenSucceed(t *testing.T) {
	f := &fakeModel{failsLeft: 1}
	sr, err := WrapRetry(f).Stream(context.Background(), nil)
	if err != nil {
		t.Fatalf("期望流式重试后成功，却报错: %v", err)
	}
	defer sr.Close()
	if f.calls != 2 {
		t.Fatalf("期望调用2次(1次失败+1次成功)，实际 %d", f.calls)
	}
}

func TestNonRetriableReturnsImmediately(t *testing.T) {
	f := &fakeModel{failsLeft: 1, err: errors.New("status code: 400, invalid request")}
	_, err := WrapRetry(f).Generate(context.Background(), nil)
	if err == nil {
		t.Fatal("400 不应被重试，应立即返回错误")
	}
	if f.calls != 1 {
		t.Fatalf("400 应只调用1次(不重试)，实际 %d", f.calls)
	}
}

func TestExhaustRetriesReturnsError(t *testing.T) {
	f := &fakeModel{failsLeft: 99} // 一直429
	_, err := WrapRetry(f).Generate(context.Background(), nil)
	if err == nil {
		t.Fatal("持续429应在重试耗尽后返回错误")
	}
	if f.calls != maxModelRetries+1 {
		t.Fatalf("期望调用 %d 次(首次+%d重试)，实际 %d", maxModelRetries+1, maxModelRetries, f.calls)
	}
}
