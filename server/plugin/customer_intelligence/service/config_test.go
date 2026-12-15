package service

import (
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model"
)

func TestClientFromEnvironmentDoesNotSilentlyFallbackToFixture(t *testing.T) {
	t.Setenv("CUSTOMER_INTELLIGENCE_DATA_MODE", "")
	t.Setenv("CUSTOMER_DATA_SERVICE_BASE_URL", "")
	t.Setenv("CUSTOMER_DATA_SERVICE_TOKEN", "")

	client, mode, err := clientFromEnvironment()
	if err == nil {
		t.Fatal("clientFromEnvironment() error = nil, want missing remote configuration error")
	}
	if client != nil {
		t.Fatalf("clientFromEnvironment() client = %T, want nil", client)
	}
	if mode != model.DataModeRemote {
		t.Fatalf("mode = %q, want remote default", mode)
	}
}

func TestClientFromEnvironmentRequiresExplicitFixtureMode(t *testing.T) {
	t.Setenv("CUSTOMER_INTELLIGENCE_DATA_MODE", "fixture")
	t.Setenv("CUSTOMER_DATA_SERVICE_BASE_URL", "")

	client, mode, err := clientFromEnvironment()
	if err != nil {
		t.Fatalf("clientFromEnvironment() error = %v", err)
	}
	if _, ok := client.(*FixtureClient); !ok {
		t.Fatalf("client = %T, want *FixtureClient", client)
	}
	if mode != model.DataModeFixture {
		t.Fatalf("mode = %q, want fixture", mode)
	}
}

func TestParseUserTokenMapRejectsInvalidOrEmptyEntries(t *testing.T) {
	t.Parallel()
	if _, err := parseUserTokenMap(`{"abc":"token"}`); !IsErrorKind(err, ErrorInvalidRequest) {
		t.Fatalf("invalid user ID error = %v", err)
	}
	if _, err := parseUserTokenMap(`{"42":""}`); !IsErrorKind(err, ErrorInvalidRequest) {
		t.Fatalf("empty token error = %v", err)
	}
	result, err := parseUserTokenMap(`{"42":" manager-token "}`)
	if err != nil || result[42] != "manager-token" {
		t.Fatalf("valid token map = %#v, err=%v", result, err)
	}
}
