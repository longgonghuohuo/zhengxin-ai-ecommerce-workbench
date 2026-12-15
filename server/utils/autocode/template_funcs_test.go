package autocode

import (
	"strings"
	"testing"

	systemReq "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
)

func TestGenerateSearchConditionsTimeBetween(t *testing.T) {
	conditions := GenerateSearchConditions([]*systemReq.AutoCodeField{
		{
			FieldName:       "ArrivalAt",
			FieldType:       "time.Time",
			ColumnName:      "arrival_at",
			FieldSearchType: "BETWEEN",
		},
	})

	if strings.Contains(conditions, "%!(EXTRA") {
		t.Fatalf("unexpected fmt residue in generated conditions: %s", conditions)
	}

	expected := `db = db.Where("arrival_at BETWEEN ? AND ? ", info.ArrivalAtRange[0], info.ArrivalAtRange[1])`
	if !strings.Contains(conditions, expected) {
		t.Fatalf("expected generated conditions to contain %q, got %s", expected, conditions)
	}
}
