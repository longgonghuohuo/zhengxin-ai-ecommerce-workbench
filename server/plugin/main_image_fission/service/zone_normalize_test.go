package service

import "testing"

func TestNormalizeEndorsementZonesLeftSideTask43(t *testing.T) {
	blocks := []PlanTextBlock{
		{Role: "brand", Content: "品牌", Zone: "左上"},
		{Role: "title", Content: "主标题", Zone: "左上"},
		{Role: "subtitle", Content: "副标题", Zone: "左中部"},
		{Role: "benefit", Content: "卖点一", Zone: "底部右"},
		{Role: "benefit", Content: "卖点二", Zone: "底部"},
		{Role: "benefit", Content: "卖点三", Zone: "底部左"},
		{Role: "footer", Content: "底栏", Zone: "底部"},
	}
	normalizeEndorsementZones(blocks, &endorsementLayout{Side: "left"})
	// Bottom copy never spans the full width or the portrait side: the composed
	// portrait bleeds off the bottom edge, so "底部"/"底部左" would sit under it.
	want := []string{"左上", "顶部", "顶部", "底部右", "底部右", "底部右", "底部右"}
	for index := range blocks {
		if blocks[index].Zone != want[index] {
			t.Fatalf("block[%d].Zone = %q, want %q", index, blocks[index].Zone, want[index])
		}
	}
}

func TestNormalizeEndorsementZonesNilLayoutLeavesBlocksUnchanged(t *testing.T) {
	blocks := []PlanTextBlock{{Role: "title", Content: "标题", Zone: "左中部"}}
	normalizeEndorsementZones(blocks, nil)
	if blocks[0].Zone != "左中部" {
		t.Fatalf("nil layout changed zone to %q", blocks[0].Zone)
	}
}

func TestNormalizeEndorsementZonesRightSideKeepsProductFooter(t *testing.T) {
	blocks := []PlanTextBlock{
		{Role: "title", Content: "标题", Zone: "左上"},
		{Role: "benefit", Content: "卖点", Zone: "底部左"},
		{Role: "footer", Content: "底栏", Zone: "底部"},
	}
	normalizeEndorsementZones(blocks, &endorsementLayout{Side: "right"})
	if blocks[0].Zone != "顶部" || blocks[1].Zone != "底部左" || blocks[2].Zone != "底部左" {
		t.Fatalf("right-side zones = %#v", blocks)
	}
}
