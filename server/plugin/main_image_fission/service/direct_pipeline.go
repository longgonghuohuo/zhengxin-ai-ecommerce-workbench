package service

import (
	"context"
	"errors"
	"fmt"

	mifModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

type imageEditFunc func(context.Context, mm.Model, []imageInput, string, string) ([]byte, string, error)
type locateComposeFunc func(context.Context, mm.Model, []byte, string, endorsementLayout, *referenceLayout, *lockedLayers, *referenceGroup, []string) (layoutGenerationResult, error)

func handleGenerateAttempt(run func() error, onFailure func(error)) error {
	if err := run(); err != nil {
		onFailure(err)
		return err
	}
	return nil
}

// Sent verbatim ahead of the compiled prompt on the single retry after the
// locator found an invented person in the base image.
const extraPersonRetryBlock = "【重要·上一次生成被拒绝】上一张图里出现了人物，被系统拦截。这次整张图绝对不能有任何人、模特、人脸、半身像、手、手臂或身体局部，也不要用人影、剪影或倒影暗示人物。画面里只允许有产品、场景背景和文字。\n"

// maxExtraPersonAttempts bounds paid image calls per plan when the model keeps
// inventing a person or writing into the reserved column: one normal attempt
// plus one hardened retry, shared by both causes.
const maxExtraPersonAttempts = 2

func textIntrusionRetryBlock(layout endorsementLayout) string {
	side, productSide := "左", "右"
	if layout.Side == "right" {
		side, productSide = "右", "左"
	}
	return fmt.Sprintf("【重要·上一次生成被拒绝】上一张图有文字落进了%s侧代言人预留区（横带以下直到画布底边），被系统拦截。这次所有文字只能放在顶部横带或%s侧商品下方，底部信息不得横贯全幅，预留区内只画连续背景。\n", side, productSide)
}

func generateDirectImage(ctx context.Context, imageModel mm.Model, inputs []imageInput, prompt string, hasGroup bool, visionModel mm.Model, layout endorsementLayout, template *referenceLayout, layers *lockedLayers, preserved *referenceGroup, expected []string, generate imageEditFunc, locate locateComposeFunc) (layoutGenerationResult, error) {
	if hasGroup && locate == nil {
		return layoutGenerationResult{}, fmt.Errorf("代言组合定位器未配置")
	}
	attemptPrompt := prompt
	retryCause := ""
	for attempt := 1; ; attempt++ {
		raw, mime, err := generate(ctx, imageModel, inputs, attemptPrompt, "1024x1024")
		if err != nil {
			return layoutGenerationResult{}, err
		}
		if err := validateSquareMainImage(raw, mime); err != nil {
			return layoutGenerationResult{}, err
		}
		if !hasGroup {
			return layoutGenerationResult{Content: raw, MIMEType: mime, Metadata: map[string]any{"pipeline": "direct-v2", "promptVersion": mifModel.PromptVersion}}, nil
		}
		result, err := locate(ctx, visionModel, raw, mime, layout, template, layers, preserved, expected)
		if err == nil {
			if attempt > 1 {
				result.Metadata["retry"] = map[string]any{"attempts": attempt, "cause": retryCause}
				if retryCause == "extraPerson" {
					result.Metadata["extraPerson"] = map[string]any{"detected": attempt - 1, "regenerated": true}
				}
			}
			if containsString(result.Overlap, "text") && attempt < maxExtraPersonAttempts {
				retryCause = "textOverlap"
				attemptPrompt = textIntrusionRetryBlock(layout) + prompt
				continue
			}
			return result, nil
		}
		if !errors.Is(err, errExtraPerson) {
			return result, err
		}
		if attempt >= maxExtraPersonAttempts {
			return layoutGenerationResult{}, fmt.Errorf("图片模型连续 %d 次在底图里生成了额外人物，已全部拦截，未叠加代言人；请调整方案后重新生成", attempt)
		}
		retryCause = "extraPerson"
		attemptPrompt = extraPersonRetryBlock + prompt
	}
}
