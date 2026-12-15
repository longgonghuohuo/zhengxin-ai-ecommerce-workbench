package agent_builder

import "testing"

func TestNormalizeAnthropicBaseURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "gateway root", in: "https://api.openlux.ai", want: "https://api.openlux.ai"},
		{name: "gateway v1", in: "https://api.openlux.ai/v1", want: "https://api.openlux.ai"},
		{name: "gateway v1 trailing slash", in: " https://api.openlux.ai/v1/ ", want: "https://api.openlux.ai"},
		{name: "gateway path prefix", in: "https://gateway.example.com/anthropic/v1", want: "https://gateway.example.com/anthropic"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := normalizeAnthropicBaseURL(tt.in); got != tt.want {
				t.Fatalf("normalizeAnthropicBaseURL(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
