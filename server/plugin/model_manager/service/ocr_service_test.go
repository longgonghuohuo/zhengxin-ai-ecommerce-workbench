package service

import (
	"strings"
	"testing"
)

// groundingSample 来自 DeepSeek-OCR(硅基流动) grounding 模式的真实输出片段。
const groundingSample = "<|ref|>title<|/ref|><|det|>[[44, 88, 790, 164]]<|/det|>\n" +
	"# 示例公司·出库单No.EX-20260728-001\n\n" +
	"<|ref|>text<|/ref|><|det|>[[43, 220, 506, 273]]<|/det|>\n" +
	"客户名称：某某科技有限公司\n\n" +
	"<|ref|>text<|/ref|><|det|>[[43, 355, 605, 411]]<|/det|>\n" +
	"商品：DeepSeek-OCR识图服务 数量：3套"

func TestStripGroundingMarkers(t *testing.T) {
	got := stripGroundingMarkers(groundingSample)
	want := "# 示例公司·出库单No.EX-20260728-001\n\n客户名称：某某科技有限公司\n\n商品：DeepSeek-OCR识图服务 数量：3套"
	if got != want {
		t.Errorf("剥离 grounding 标记后正文不符\n got: %q\nwant: %q", got, want)
	}

	// 无标记的普通输出应原样返回（仅去首尾空白）
	if got := stripGroundingMarkers("  hello world \n"); got != "hello world" {
		t.Errorf("普通输出被误改: %q", got)
	}
}

func TestParseGroundingBlocks(t *testing.T) {
	blocks := parseGroundingBlocks(groundingSample)
	if len(blocks) != 3 {
		t.Fatalf("版面块数量 = %d, want 3", len(blocks))
	}

	if blocks[0].Label != "title" {
		t.Errorf("第一块类型 = %q, want title", blocks[0].Label)
	}
	if want := "# 示例公司·出库单No.EX-20260728-001"; blocks[0].Text != want {
		t.Errorf("第一块文字 = %q, want %q", blocks[0].Text, want)
	}
	wantBox := []int{44, 88, 790, 164}
	if len(blocks[0].Box) != 4 {
		t.Fatalf("第一块坐标长度 = %d, want 4", len(blocks[0].Box))
	}
	for i, v := range wantBox {
		if blocks[0].Box[i] != v {
			t.Errorf("第一块坐标[%d] = %d, want %d", i, blocks[0].Box[i], v)
		}
	}

	// 末块文字要取到字符串结尾，不能被吞
	if want := "商品：DeepSeek-OCR识图服务 数量：3套"; blocks[2].Text != want {
		t.Errorf("末块文字 = %q, want %q", blocks[2].Text, want)
	}

	// 无 grounding 标记时返回空切片(非 nil)，避免前端 map 崩
	if got := parseGroundingBlocks("plain text"); got == nil || len(got) != 0 {
		t.Errorf("无标记输入应返回空切片, got %#v", got)
	}
}

// TestLooksDegenerate 退化复读检测。
// 正样本取自真实调用：给 DeepSeek-OCR 一张纯色块(无任何文字)的图，
// 它复读 "North/South/East/West" 直到烧光 1024 token，共 5000+ 字符。
func TestLooksDegenerate(t *testing.T) {
	degenerate := "Diagonal East West North East South" +
		strings.Repeat("SouthSouthNorthNorthEastEastWestWestNorthNorthSouthSouth", 40)
	if !looksDegenerate(degenerate) {
		t.Error("真实复读样本未被判定为退化")
	}

	// 正常中文长文不能误杀
	normalCN := strings.Repeat("这是一份出库单，客户名称某某科技有限公司，商品明细与金额如下所列。", 1) +
		"单价一千二百八十元整，合计三千八百四十元整。开票日期二零二六年七月二十八日，支付方式支付宝。" +
		"备注：发货日下午两点前下单当日发出，逾期顺延至次日。收货地址以订单填写为准，如有变更请提前联系客服。" +
		"本单据一式两联，第一联客户留存，第二联财务归档，涂改无效。"
	if looksDegenerate(normalCN) {
		t.Errorf("正常中文长文被误判为退化(长度 %d)", len([]rune(normalCN)))
	}

	// 正常英文长文不能误杀（英文字符集小，是最容易误杀的一类）
	normalEN := "The quick brown fox jumps over the lazy dog near the riverbank at dawn. " +
		"Invoice number HT-20260728-001 was issued to Guangzhou Wanniuhui Technology Co Ltd. " +
		"Payment terms are net thirty days from the invoice date, settled via Alipay or bank transfer. " +
		"Shipping occurs same day for orders placed before two in the afternoon, otherwise next business day. " +
		"Please retain this document for your accounting records and contact support with any discrepancy."
	if looksDegenerate(normalEN) {
		t.Errorf("正常英文长文被误判为退化(长度 %d)", len([]rune(normalEN)))
	}

	// 短文本一律不判（没有统计意义，误杀代价高）
	if looksDegenerate(strings.Repeat("ab", 50)) {
		t.Error("短文本不应判定退化")
	}
}

// TestParseGroundingBlocksMultiBox 一个 det 里含多个框时只取第一个作为外接框。
func TestParseGroundingBlocksMultiBox(t *testing.T) {
	s := "<|ref|>table<|/ref|><|det|>[[10, 20, 30, 40], [50, 60, 70, 80]]<|/det|>\n表格内容"
	blocks := parseGroundingBlocks(s)
	if len(blocks) != 1 {
		t.Fatalf("块数 = %d, want 1", len(blocks))
	}
	if len(blocks[0].Box) != 4 || blocks[0].Box[0] != 10 || blocks[0].Box[3] != 40 {
		t.Errorf("多框场景坐标 = %v, want [10 20 30 40]", blocks[0].Box)
	}
}
