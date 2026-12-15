package service

import (
	"context"
	"testing"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type configuredImageTestTool struct{}

func (configuredImageTestTool) Info(context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{Name: "image_generator"}, nil
}

func (configuredImageTestTool) InvokableRun(context.Context, string, ...tool.Option) (string, error) {
	return `{}`, nil
}

func TestAppendConfiguredImageTools(t *testing.T) {
	previous := configuredImageToolProvider
	t.Cleanup(func() { configuredImageToolProvider = previous })

	var calls int
	var gotSessionID string
	var gotUserID, gotOrgID, gotModelID uint
	RegisterConfiguredImageToolProvider(func(_ context.Context, sessionID string, userID, orgID, modelID uint) []tool.BaseTool {
		calls++
		gotSessionID = sessionID
		gotUserID = userID
		gotOrgID = orgID
		gotModelID = modelID
		return []tool.BaseTool{configuredImageTestTool{}}
	})

	modelID := uint(42)
	got := appendConfiguredImageTools(context.Background(), nil, "session-1", 7, 9, &modelID, false)

	if calls != 1 {
		t.Fatalf("configured provider calls = %d, want 1", calls)
	}
	if len(got) != 1 {
		t.Fatalf("tool count = %d, want 1", len(got))
	}
	if gotSessionID != "session-1" || gotUserID != 7 || gotOrgID != 9 || gotModelID != 42 {
		t.Fatalf("provider args = (%q, %d, %d, %d), want (%q, %d, %d, %d)",
			gotSessionID, gotUserID, gotOrgID, gotModelID, "session-1", 7, 9, 42)
	}
}

func TestAppendConfiguredImageToolsSkipsUnavailableConfiguration(t *testing.T) {
	previous := configuredImageToolProvider
	t.Cleanup(func() { configuredImageToolProvider = previous })

	var calls int
	RegisterConfiguredImageToolProvider(func(context.Context, string, uint, uint, uint) []tool.BaseTool {
		calls++
		return []tool.BaseTool{configuredImageTestTool{}}
	})

	t.Run("no selected model", func(t *testing.T) {
		got := appendConfiguredImageTools(context.Background(), nil, "session-1", 7, 9, nil, false)
		if len(got) != 0 {
			t.Fatalf("tool count = %d, want 0", len(got))
		}
	})

	t.Run("fixed agent already has image tool", func(t *testing.T) {
		modelID := uint(42)
		got := appendConfiguredImageTools(context.Background(), nil, "session-1", 7, 9, &modelID, true)
		if len(got) != 0 {
			t.Fatalf("tool count = %d, want 0", len(got))
		}
	})

	if calls != 0 {
		t.Fatalf("configured provider calls = %d, want 0", calls)
	}
}

func TestAppendConfiguredImageToolsWithoutPluginIsNoop(t *testing.T) {
	previous := configuredImageToolProvider
	t.Cleanup(func() { configuredImageToolProvider = previous })
	configuredImageToolProvider = nil

	modelID := uint(42)
	existing := []tool.BaseTool{configuredImageTestTool{}}
	got := appendConfiguredImageTools(context.Background(), existing, "session-1", 7, 9, &modelID, false)

	if len(got) != len(existing) {
		t.Fatalf("tool count = %d, want existing count %d", len(got), len(existing))
	}
}
