package service

import (
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model"
)

// 测试数据全部为合成样本，不含真实客户名称、SKU 与图片。
// 模拟分组布局，产品名、SKU 和测试时间只出现在每组第一行。
func sampleRecords() [][]string {
	return [][]string{
		{"实验产品简称", "实验产品sku", "测试时间", "实验版本", "实验图片", "流量配比",
			"搜索曝光PV", "曝光UV", "点击PV", "点击UV", "CTR(点击PV/曝光PV)", "UCTR(点击UV/曝光UV)",
			"数据反馈", "分析", "下一步测试的方向"},
		{"样例商品A主图实验", "900000000001", "2026-05-07 16:00:00至2026-05-21 16:00:00", "对照组", "ID_AAA1", "0.25",
			"2000", "1600", "200", "180", "0.1000", "0.1125", "基线", "组内分析", "下一轮方向"},
		{"", "", "", "实验组1", "ID_AAA2", "0.25",
			"1980", "1580", "230", "205", "0.1162", "0.1297", "略高", "", ""},
		// 表内 UCTR 故意写错，用于验证对账能抓出来
		{"", "", "", "实验组2", "ID_AAA3", "0.25",
			"1990", "1590", "260", "240", "0.1307", "0.2000", "口径存疑", "", ""},
		// 同实验同版本重复出现，属于旧快照
		{"", "", "", "实验组1", "ID_AAA9", "0.25",
			"1975", "1575", "232", "206", "0.1175", "0.1308", "重复快照", "", ""},
		// 第二轮实验：曝光量很小，且没有对照组
		{"样例商品B主图实验", "900000000002", "2026-06-01 18:00:00至2026-06-15 18:00:00", "实验组1", "ID_BBB1", "0.5",
			"120", "90", "20", "18", "0.1667", "0.2000", "样本很小", "", ""},
	}
}

func TestAssembleRowsFillsMergedCellsDownward(t *testing.T) {
	rows, err := AssembleRows(sampleRecords())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rows) != 5 {
		t.Fatalf("rows = %d, want 5", len(rows))
	}
	for i := 0; i < 4; i++ {
		if rows[i].Name != "样例商品A主图实验" || rows[i].SKU != "900000000001" {
			t.Fatalf("row %d lost its merged experiment identity: %+v", i, rows[i])
		}
		if !strings.HasPrefix(rows[i].Window, "2026-05-07") {
			t.Fatalf("row %d lost its merged window: %q", i, rows[i].Window)
		}
	}
	if rows[4].Name != "样例商品B主图实验" {
		t.Fatalf("second experiment did not start a new identity: %+v", rows[4])
	}
	if rows[0].ImpressionUV != 1600 || rows[0].ClickUV != 180 {
		t.Fatalf("metrics were not parsed: %+v", rows[0])
	}
	if rows[0].ImageRef != "ID_AAA1" {
		t.Fatalf("image reference lost: %q", rows[0].ImageRef)
	}
}

func TestAssembleRowsRejectsMissingRequiredColumns(t *testing.T) {
	records := [][]string{
		{"实验产品简称", "实验版本", "曝光UV"},
		{"缺列样例", "对照组", "100"},
	}
	if _, err := AssembleRows(records); err == nil {
		t.Fatal("expected an error when 点击UV column is missing")
	}
	if _, err := AssembleRows([][]string{{"实验版本"}}); err == nil {
		t.Fatal("expected an error when there is no data row")
	}
}

func TestBuildParsedResultDropsOldSnapshotsAndCountsCorrectly(t *testing.T) {
	rows, err := AssembleRows(sampleRecords())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result, issues := BuildParsedResult(rows)

	if result.SourceRows != 5 {
		t.Fatalf("sourceRows = %d, want 5", result.SourceRows)
	}
	if result.DuplicateRows != 1 {
		t.Fatalf("duplicateRows = %d, want 1", result.DuplicateRows)
	}
	if result.AnalysisRows != 4 {
		t.Fatalf("analysisRows = %d, want 4 (5 source rows minus 1 duplicate)", result.AnalysisRows)
	}
	if result.ExperimentCount != 2 {
		t.Fatalf("experimentCount = %d, want 2", result.ExperimentCount)
	}
	if result.UniqueImages != 5 {
		t.Fatalf("uniqueImages = %d, want 5", result.UniqueImages)
	}
	if got := countIssues(issues, model.IssueDuplicateSnapshot); got != 1 {
		t.Fatalf("duplicate issues = %d, want 1", got)
	}

	first := result.Experiments[0]
	if first.Analysis != "组内分析" || first.NextStep != "下一轮方向" {
		t.Fatalf("experiment-level analysis was not carried over: %+v", first)
	}
	if first.WindowStart == nil || first.WindowEnd == nil {
		t.Fatalf("window was not parsed: %+v", first)
	}
	if first.WindowStart.Format("2006-01-02 15:04") != "2026-05-07 16:00" {
		t.Fatalf("windowStart = %v, want 2026-05-07 16:00", first.WindowStart)
	}

	// 保留的必须是后出现的那一行（第 5 行），旧快照（第 3 行）被丢弃。
	var kept model.ParsedVariant
	for _, variant := range first.Variants {
		if variant.Label == "实验组1" {
			kept = variant
		}
	}
	if kept.Row != 5 || kept.ImageRef != "ID_AAA9" {
		t.Fatalf("kept the wrong snapshot for 实验组1: %+v", kept)
	}
}

func TestBuildParsedResultFlagsUctrMismatchSmallSampleAndMissingControl(t *testing.T) {
	rows, err := AssembleRows(sampleRecords())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_, issues := BuildParsedResult(rows)

	if got := countIssues(issues, model.IssueUCTRMismatch); got != 1 {
		t.Fatalf("uctr mismatch issues = %d, want 1", got)
	}
	if got := countIssues(issues, model.IssueSmallSample); got != 1 {
		t.Fatalf("small sample issues = %d, want 1", got)
	}
	if got := countIssues(issues, model.IssueMissingField); got != 1 {
		t.Fatalf("missing control issues = %d, want 1", got)
	}
	for _, issue := range issues {
		if strings.TrimSpace(issue.Detail) == "" {
			t.Fatalf("issue %+v has no human-readable detail", issue)
		}
	}
}

func TestBuildParsedResultMarksControlRole(t *testing.T) {
	rows, err := AssembleRows(sampleRecords())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result, _ := BuildParsedResult(rows)

	controls := 0
	for _, variant := range result.Experiments[0].Variants {
		if variant.Role == model.VariantRoleControl {
			controls++
		}
	}
	if controls != 1 {
		t.Fatalf("control count = %d, want exactly 1", controls)
	}
}

func countIssues(issues []model.IntakeIssue, kind string) int {
	total := 0
	for _, issue := range issues {
		if issue.Kind == kind {
			total++
		}
	}
	return total
}

// excelize 的 GetRows 返回格式化后的值，点击率列拿到的是 "11.75%" 而不是 0.1175。
// 这个用例来自一次真实回归：不处理百分号会让 UCTR 对账整个静默失效。
func TestParseFloatHandlesPercentFormattedCells(t *testing.T) {
	cases := []struct {
		raw  string
		want float64
	}{
		{"11.75%", 0.1175},
		{" 13.52 % ", 0.1352},
		{"0.1175", 0.1175},
		{"1,557", 1557},
		{"1024.375", 1024.375},
		{"", 0},
		{"—", 0},
	}
	for _, tc := range cases {
		got := parseFloat(tc.raw)
		if diff := got - tc.want; diff > 1e-9 || diff < -1e-9 {
			t.Errorf("parseFloat(%q) = %v, want %v", tc.raw, got, tc.want)
		}
	}
}

// 源表里 UCTR 写成百分比时，对账仍然必须能抓出不一致。
func TestBuildParsedResultCatchesMismatchOnPercentFormattedSheet(t *testing.T) {
	records := [][]string{
		{"实验产品简称", "实验产品sku", "测试时间", "实验版本", "曝光UV", "点击UV", "UCTR(点击UV/曝光UV)"},
		{"样例实验", "900000000003", "2026-05-07 16:00:00至2026-05-21 16:00:00", "对照组", "1600", "180", "11.25%"},
		{"", "", "", "实验组1", "1590", "240", "20.00%"},
	}
	rows, err := AssembleRows(records)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_, issues := BuildParsedResult(rows)
	if got := countIssues(issues, model.IssueUCTRMismatch); got != 1 {
		t.Fatalf("uctr mismatch issues = %d, want 1", got)
	}
}
