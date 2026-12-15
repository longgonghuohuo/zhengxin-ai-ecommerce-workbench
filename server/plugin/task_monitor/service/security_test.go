package service

import (
	"strings"
	"testing"

	"github.com/hibiken/asynq"
)

func TestPaidTaskPayloadAndDiagnosticsAreRedacted(t *testing.T) {
	secret := "customer private prompt and https://private.invalid/input.png"
	item := toTaskItem(&asynq.TaskInfo{
		ID:      "task-1",
		Queue:   "default",
		Type:    "aiImageGen:generate",
		State:   asynq.TaskStatePending,
		Payload: []byte(secret),
		Result:  []byte(secret),
		LastErr: secret,
	})
	for name, value := range map[string]string{
		"payload": item.Payload,
		"result":  item.Result,
		"lastErr": item.LastErr,
	} {
		if strings.Contains(value, secret) || strings.Contains(value, "private.invalid") {
			t.Fatalf("%s leaked paid task data: %q", name, value)
		}
	}
}

func TestGenericTaskActionsFailClosedForPaidAndUnknownTypes(t *testing.T) {
	for _, taskType := range []string{
		"aiImageGen:generate",
		"aiImageGen:videoGenerate",
		"main-image-fission:generate",
		"unknown:handler",
	} {
		if genericTaskActionAllowed(taskType) {
			t.Fatalf("generic action allowed unsafe task type %q", taskType)
		}
	}
	if !genericTaskActionAllowed("system:clear_table") {
		t.Fatal("known safe scheduled system task was rejected")
	}
}
