package initialize

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestAsynqPanicLogOmitsPayloadAndPanicValue(t *testing.T) {
	core, observed := observer.New(zap.DebugLevel)
	previousMux, previousLog := global.GVA_ASYNQ_MUX, global.GVA_LOG
	global.GVA_ASYNQ_MUX, global.GVA_LOG = asynq.NewServeMux(), zap.New(core)
	t.Cleanup(func() {
		global.GVA_ASYNQ_MUX, global.GVA_LOG = previousMux, previousLog
	})
	registerAsynqMiddlewares()

	const secret = "customer prompt https://private.invalid/input.png"
	global.GVA_ASYNQ_MUX.HandleFunc("privacy:test", func(context.Context, *asynq.Task) error {
		panic(secret)
	})
	func() {
		defer func() { _ = recover() }()
		_ = global.GVA_ASYNQ_MUX.ProcessTask(context.Background(), asynq.NewTask("privacy:test", []byte(secret)))
	}()

	encoded := ""
	for _, entry := range observed.All() {
		encoded += entry.Message + fmt.Sprint(entry.ContextMap())
	}
	if strings.Contains(encoded, secret) || strings.Contains(encoded, "private.invalid") {
		t.Fatalf("panic logging leaked payload or panic value: %s", encoded)
	}
	if !strings.Contains(encoded, "privacy:test") {
		t.Fatalf("panic logging lost safe task identity: %s", encoded)
	}
}
