package service

import (
	"strings"
	"testing"
)

func TestParseMetricCSVNormalizesHeadersAndMoney(t *testing.T) {
	content := strings.Join([]string{
		"素材版本ID,平台,店铺,商品标识,投放位置,开始日期,结束日期,曝光量,点击量,订单量,GMV",
		"101,天猫,旗舰店,ITEM-9,搜索主图,2026-07-01,2026-07-07,1000,37,5,1288.60",
	}, "\n")

	rows, errors := parseMetricCSV(strings.NewReader(content), 7)
	if len(errors) != 0 {
		t.Fatalf("expected no row errors, got %+v", errors)
	}
	if len(rows) != 1 {
		t.Fatalf("expected one row, got %d", len(rows))
	}
	row := rows[0]
	if row.AssetVersionID != 101 || row.Impressions != 1000 || row.Clicks != 37 || row.Orders != 5 {
		t.Fatalf("unexpected parsed counters: %+v", row)
	}
	if row.GMVCents != 128860 {
		t.Fatalf("expected 128860 cents, got %d", row.GMVCents)
	}
	if row.SourceRow != 2 || row.SourceHash == "" || row.BatchMarker != 7 {
		t.Fatalf("source identity was not recorded: %+v", row)
	}
}

func TestParseMetricCSVRejectsInvalidBusinessData(t *testing.T) {
	content := strings.Join([]string{
		"asset_version_id,platform,store_name,listing_id,placement,start_date,end_date,impressions,clicks,orders,gmv",
		"8,抖音,店铺,A-1,商城主图,2026-07-02,2026-07-01,10,11,-1,-3.5",
	}, "\n")

	rows, errors := parseMetricCSV(strings.NewReader(content), 1)
	if len(rows) != 0 {
		t.Fatalf("invalid row must not be returned: %+v", rows)
	}
	if len(errors) != 1 || errors[0].Row != 2 {
		t.Fatalf("expected one row-2 error, got %+v", errors)
	}
	message := errors[0].Message
	for _, want := range []string{"点击量不能大于曝光量", "结束日期不能早于开始日期", "订单量不能为负数", "GMV不能为负数"} {
		if !strings.Contains(message, want) {
			t.Fatalf("expected error %q in %q", want, message)
		}
	}
}

func TestParseMetricCSVRejectsDuplicateRowsWithinBatch(t *testing.T) {
	content := strings.Join([]string{
		"asset_version_id,platform,store_name,listing_id,placement,start_date,end_date,impressions,clicks,orders,gmv",
		"8,淘宝,店铺,A-1,搜索主图,2026-07-01,2026-07-07,100,5,1,90",
		"8,淘宝,店铺,A-1,搜索主图,2026-07-01,2026-07-07,100,5,1,90",
	}, "\n")

	rows, errors := parseMetricCSV(strings.NewReader(content), 1)
	if len(rows) != 1 || len(errors) != 1 {
		t.Fatalf("expected one accepted and one rejected duplicate, rows=%+v errors=%+v", rows, errors)
	}
	if errors[0].Row != 3 || !strings.Contains(errors[0].Message, "重复") {
		t.Fatalf("unexpected duplicate error: %+v", errors[0])
	}
}
