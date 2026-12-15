package service

import (
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
)

func NextStage(current model.ApplicationStage, decision model.DecisionType, hasFinalInterview bool) (model.ApplicationStage, model.FinalOutcome, error) {
	if current == model.StageEnded {
		return "", "", fmt.Errorf("本次应聘已结束，不能继续流转")
	}
	switch decision {
	case model.DecisionHold:
		return current, "", nil
	case model.DecisionReject:
		return model.StageEnded, model.OutcomeRejected, nil
	case model.DecisionNoShow:
		return model.StageEnded, model.OutcomeNoShow, nil
	case model.DecisionCandidateWithdrew:
		return model.StageEnded, model.OutcomeCandidateWithdrew, nil
	case model.DecisionTerminate:
		return model.StageEnded, model.OutcomeTerminated, nil
	case model.DecisionOfferIntent:
		if current != model.StageFinalDecision {
			return "", "", fmt.Errorf("只有最终决定阶段可以记录拟录用")
		}
		return model.StageEnded, model.OutcomeOfferIntent, nil
	case model.DecisionAdvance:
		switch current {
		case model.StageResumeScreening:
			return model.StageHRInterview, "", nil
		case model.StageHRInterview:
			return model.StageBusinessInterview, "", nil
		case model.StageBusinessInterview:
			if hasFinalInterview {
				return model.StageFinalInterview, "", nil
			}
			return model.StageFinalDecision, "", nil
		case model.StageFinalInterview:
			return model.StageFinalDecision, "", nil
		default:
			return "", "", fmt.Errorf("当前阶段不能使用进入下一阶段")
		}
	default:
		return "", "", fmt.Errorf("不支持的招聘决定: %s", decision)
	}
}

func StageQuestion(stage model.ApplicationStage) string {
	switch stage {
	case model.StageResumeScreening:
		return "是否进入 HR 一面？"
	case model.StageHRInterview:
		return "是否进入业务二面？"
	case model.StageBusinessInterview:
		return "是否进入下一轮面试？"
	case model.StageFinalInterview:
		return "是否进入最终决定？"
	case model.StageFinalDecision:
		return "是否拟录用该候选人？"
	case model.StageEnded:
		return "本次应聘已结束"
	default:
		return "请完成当前招聘判断"
	}
}

func TaskQuestion(stage model.ApplicationStage, hasFinalInterview bool) string {
	if stage == model.StageBusinessInterview {
		if hasFinalInterview {
			return "是否进入终面？"
		}
		return "是否进入最终决定？"
	}
	return StageQuestion(stage)
}
