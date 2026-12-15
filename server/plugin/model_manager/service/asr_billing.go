package service

import (
	"context"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service/external_api"
	orgReqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
)

// ASR 计费集中入口。
// 设计：扣款逻辑只此一处——任何经由 AsrService 的转写都会在成功后自动按音频时长扣组织积分，
// 调用方无需各自在调用点扣款，只需通过 WithASRBilling 把「谁来付费」(组织/用户)随 ctx 带进来。

const (
	PointSourceASR = "asr_transcribe" // ASR 转写积分来源
	PointTxnASR    = "语音转写"           // 交易类型展示名
)

type asrBillingKey struct{}

// asrBillingCtx 随 ctx 传递的 ASR 计费身份。
type asrBillingCtx struct {
	OrgID           uint
	UserID          uint
	DurationSecHint int    // 已知音频时长(秒)；<=0 则由转写分句末端估算
	Remarks         string // 计费备注(如「视频转文案」)
}

// WithASRBilling 把 ASR 计费身份注入 ctx。之后经由 AsrService 的转写成功即自动扣组织积分。
// orgID=0 视为无组织(系统内部调用)，不扣款。durationSecHint 可传已知音频时长(秒)，<=0 则自动估算。
func WithASRBilling(ctx context.Context, orgID, userID uint, durationSecHint int, remarks string) context.Context {
	return context.WithValue(ctx, asrBillingKey{}, asrBillingCtx{
		OrgID:           orgID,
		UserID:          userID,
		DurationSecHint: durationSecHint,
		Remarks:         remarks,
	})
}

func asrBillingFrom(ctx context.Context) (asrBillingCtx, bool) {
	v, ok := ctx.Value(asrBillingKey{}).(asrBillingCtx)
	return v, ok
}

// BillASR 集中扣款入口：兼容只使用默认 ASR 的历史调用。
// best-effort：无组织/无时长/未配价则跳过；失败仅记日志，不阻断已完成的转写。
// 任何 ASR 实现(含未来非 AsrService 的路径)都可直接调用本函数集中扣款。
func BillASR(ctx context.Context, orgID, userID uint, durationSec int, remarks string) {
	BillASRForModel(ctx, orgID, userID, 0, durationSec, remarks)
}

// BillASRForModel 按实际使用的 ASR 模型扣组织积分。用户可选模型的调用必须传 modelID。
func BillASRForModel(ctx context.Context, orgID, userID, modelID uint, durationSec int, remarks string) {
	if orgID == 0 || durationSec <= 0 {
		return
	}
	pts, err := ASRPointsForModel(ctx, modelID, durationSec)
	if err != nil {
		global.GVA_LOG.Warn("[ASR计费] 计算积分失败(跳过扣费)", zap.Error(err))
		return
	}
	if pts <= 0 {
		return
	}
	req := orgReqModel.PointsRequest{
		OrgNodeId:       orgID,
		Points:          pts,
		TransactionType: PointTxnASR,
		OperatorID:      userID,
		OperatorType:    "user",
		Source:          PointSourceASR,
		Remarks:         remarks,
	}
	if err := orgService.Service.Organizational.DeductPoints(req); err != nil {
		global.GVA_LOG.Warn("[ASR计费] 扣除积分失败(best-effort)",
			zap.Uint("org", orgID), zap.Int("points", pts), zap.Error(err))
	}
}

// billASRForResult 转写成功后自动结算：从 ctx 取计费身份；时长优先用调用方提示，否则按分句末端估算。
func billASRForResult(ctx context.Context, modelID uint, res *external_api.TranscribeResult) {
	info, ok := asrBillingFrom(ctx)
	if !ok || info.OrgID == 0 {
		return // 未带计费身份(系统内部/未指定付费组织)则不扣
	}
	dur := info.DurationSecHint
	if dur <= 0 {
		dur = audioDurationSecFromResult(res)
	}
	BillASRForModel(ctx, info.OrgID, info.UserID, modelID, dur, info.Remarks)
}

// billASRForBytes 流式转写成功后自动结算：时长优先用调用方提示，否则按字节数+格式估算。
func billASRForBytes(ctx context.Context, modelID uint, byteLen int, format string) {
	info, ok := asrBillingFrom(ctx)
	if !ok || info.OrgID == 0 {
		return // 未带计费身份(系统内部/未指定付费组织)则不扣
	}
	dur := info.DurationSecHint
	if dur <= 0 {
		dur = estAudioDurationByBytes(byteLen, format)
	}
	BillASRForModel(ctx, info.OrgID, info.UserID, modelID, dur, info.Remarks)
}

// estAudioDurationByBytes 按字节数与音频格式粗估时长(秒)。流式无分句时间轴，只能据码率估。
func estAudioDurationByBytes(byteLen int, format string) int {
	bytesPerSec := 16000 // 默认按 ~128kbps 估
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "wav", "pcm", "raw":
		bytesPerSec = 32000 // 16kHz/16bit/单声道
	case "amr":
		bytesPerSec = 1600 // amr-nb ~12.8kbps
	case "mp3", "ogg", "ogg_opus", "opus":
		bytesPerSec = 16000
	}
	d := byteLen / bytesPerSec
	if d < 1 {
		d = 1
	}
	return d
}

// audioDurationSecFromResult 由转写分句末端时间(ms)估算音频时长(秒，向上取整)。
func audioDurationSecFromResult(res *external_api.TranscribeResult) int {
	if res == nil {
		return 0
	}
	maxEnd := 0
	for _, u := range res.Utterances {
		if u.EndTime > maxEnd {
			maxEnd = u.EndTime
		}
	}
	if maxEnd <= 0 {
		return 0
	}
	return (maxEnd + 999) / 1000 // 向上取整到秒
}
