package api

import (
	"reflect"
	"testing"

	productService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/product_analysis/service"
)

func TestNormalizeKnowledgeBaseIDsIsBoundedAndDeterministic(t *testing.T) {
	t.Parallel()
	ids, err := normalizeKnowledgeBaseIDs([]uint{9, 2, 9, 4})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ids, []uint{2, 4, 9}) {
		t.Fatalf("unexpected IDs: %v", ids)
	}
	if _, err := normalizeKnowledgeBaseIDs([]uint{1, 2, 3, 4, 5, 6}); err == nil {
		t.Fatalf("expected more than %d knowledge bases to be rejected", productService.MaxKnowledgeBaseIDs)
	}
	if _, err := normalizeKnowledgeBaseIDs([]uint{0}); err == nil {
		t.Fatal("zero ID must be rejected")
	}
}
