package service

import (
	"context"
	"errors"
	"fmt"
	"image"
	"strings"

	mifModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

type layoutGenerationResult struct {
	Content     []byte
	MIMEType    string
	LockVersion string
	Metadata    map[string]any
	// Overlap lists element kinds the composed endorsement covers (text/product/logo).
	Overlap []string
}

var reviewProductLayoutForPlacement = reviewProductLayoutWithCopy

func locateAndCompose(ctx context.Context, vision mm.Model, raw []byte, mime string, layout endorsementLayout, template *referenceLayout, layers *lockedLayers, preserved *referenceGroup, expected []string) (layoutGenerationResult, error) {
	review := layoutReview{}
	var locateErr error
	attempts := 0
	for attempts < 2 {
		attempts++
		review, locateErr = reviewProductLayoutForPlacement(ctx, vision, raw, mime, true, expected)
		if locateErr == nil || !strings.Contains(locateErr.Error(), "未返回结果") {
			break
		}
	}
	if errors.Is(locateErr, errExtraPerson) {
		return layoutGenerationResult{}, locateErr
	}
	result, err := composeReviewedLayout(raw, mime, layout, review, template, layers, preserved, locateErr != nil)
	if err != nil {
		return result, err
	}
	result.Metadata["pipeline"] = "direct-v2"
	result.Metadata["promptVersion"] = mifModel.PromptVersion
	locate := map[string]any{"attempts": attempts}
	if locateErr != nil {
		locate["error"] = safeError(locateErr)
	} else {
		locate["elements"] = review.Elements
	}
	result.Metadata["locate"] = locate
	return result, nil
}

func composeReviewedLayout(raw []byte, mime string, layout endorsementLayout, review layoutReview, template *referenceLayout, layers *lockedLayers, preserved *referenceGroup, fallback ...bool) (layoutGenerationResult, error) {
	result := layoutGenerationResult{Content: raw, MIMEType: mime, Metadata: map[string]any{}}
	useFallback := len(fallback) > 0 && fallback[0]
	source := "locate"
	if useFallback {
		source = "fallback"
	}
	if layers != nil {
		placement, err := layers.placeEndorsement(layout, review)
		if err != nil {
			return result, fmt.Errorf("计算代言组合位置失败: %w", err)
		}
		result.Content, err = layers.compose(raw, mime, placement)
		if err != nil {
			return result, err
		}
		result.MIMEType = "image/png"
		result.LockVersion = assetLockVersion
		result.Metadata["placement"] = map[string]any{"source": layout.Source, "locatorSource": source, "side": layout.Side, "heightRatio": placement.HeightRatio, "visiblePortrait": placement.VisiblePortrait, "portrait": placement.Portrait, "signature": placement.Signature, "corner": placement.Corner, "overlap": placement.Overlap}
		result.Overlap = placement.Overlap
	}
	if preserved != nil {
		var err error
		result.Content, err = preserved.compose(raw, mime, review)
		if err != nil {
			return result, err
		}
		result.MIMEType = "image/png"
		result.LockVersion = "reference-group-v1"
		visiblePortrait := image.Rectangle{}
		if template != nil && template.Portrait != nil {
			visiblePortrait = elementRect(*template.Portrait)
		}
		result.Metadata["placement"] = map[string]any{"source": layout.Source, "locatorSource": source, "side": layout.Side, "heightRatio": layout.HeightRatio, "visiblePortrait": visiblePortrait, "group": preserved.rect, "overlap": []string{}}
	}
	return result, nil
}
