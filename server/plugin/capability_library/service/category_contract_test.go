package service

import (
	"reflect"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model/request"
	capabilityResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model/response"
)

func TestCapabilityCategoryContract(t *testing.T) {
	tests := []struct {
		name   string
		typeOf reflect.Type
		fields []string
	}{
		{name: "asset", typeOf: reflect.TypeOf(model.CapabilityAsset{}), fields: []string{"PrimaryCategory", "SecondaryCategory"}},
		{name: "plan snapshot", typeOf: reflect.TypeOf(model.ClientPlanItem{}), fields: []string{"PrimaryCategory", "SecondaryCategory"}},
		{name: "asset input", typeOf: reflect.TypeOf(request.CapabilityAssetInput{}), fields: []string{"PrimaryCategory", "SecondaryCategory"}},
		{name: "asset search", typeOf: reflect.TypeOf(request.CapabilityAssetSearch{}), fields: []string{"PrimaryCategory", "SecondaryCategory"}},
		{name: "filter options", typeOf: reflect.TypeOf(capabilityResponse.CapabilityFilterOptions{}), fields: []string{"CategoryTree"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, field := range tt.fields {
				if _, exists := tt.typeOf.FieldByName(field); !exists {
					t.Errorf("%s missing field %s", tt.typeOf.Name(), field)
				}
			}
		})
	}
}
