package initialize

import (
	"context"

	systemmodel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

func Api(_ context.Context) {
	utils.RegisterApis(
		systemmodel.SysApi{Path: "/recruitment/getWorkspace", Description: "获取招聘工作台", ApiGroup: "招聘工作台", Method: "GET"},
		systemmodel.SysApi{Path: "/recruitment/createJob", Description: "创建岗位主任务及标准 v1", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/updateJobStatus", Description: "暂停或恢复岗位招聘", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/createApplication", Description: "创建候选人子任务", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/getCandidateTask", Description: "获取候选人当前任务", ApiGroup: "招聘工作台", Method: "GET"},
		systemmodel.SysApi{Path: "/recruitment/submitDecision", Description: "提交招聘阶段决定", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/saveCriterionEvidence", Description: "保存岗位标准判断证据", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/uploadContextAsset", Description: "上传候选人录音回放或简历", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/downloadContextAsset", Description: "读取候选人私有材料", ApiGroup: "招聘工作台", Method: "GET"},
		systemmodel.SysApi{Path: "/recruitment/getJobBoard", Description: "获取岗位候选人看板", ApiGroup: "招聘工作台", Method: "GET"},
		systemmodel.SysApi{Path: "/recruitment/getCandidateDossier", Description: "获取候选人完整档案", ApiGroup: "招聘工作台", Method: "GET"},
		systemmodel.SysApi{Path: "/recruitment/getMemberOptions", Description: "获取企业招聘负责人", ApiGroup: "招聘工作台", Method: "GET"},
		systemmodel.SysApi{Path: "/recruitment/getAIModels", Description: "获取招聘场景可用 AI 模型", ApiGroup: "招聘工作台", Method: "GET"},
		systemmodel.SysApi{Path: "/recruitment/getTranscriptionModels", Description: "获取可选语音转写模型及计费价格", ApiGroup: "招聘工作台", Method: "GET"},
		systemmodel.SysApi{Path: "/recruitment/getPromptVersion", Description: "获取招聘 AI 提示词", ApiGroup: "招聘工作台", Method: "GET"},
		systemmodel.SysApi{Path: "/recruitment/getResumeIntake", Description: "读取简历初筛状态", ApiGroup: "招聘工作台", Method: "GET"},
		systemmodel.SysApi{Path: "/recruitment/downloadResumeIntake", Description: "读取简历导入原件", ApiGroup: "招聘工作台", Method: "GET"},
		systemmodel.SysApi{Path: "/recruitment/saveJobDraft", Description: "保存岗位招聘卡草稿", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/publishJob", Description: "正式创建岗位招聘卡", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/generateJobCard", Description: "根据 JD 和招聘需求澄清生成岗位卡", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/prefillClarification", Description: "根据 JD 生成可修改的招聘需求澄清初稿", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/clarifyJob", Description: "AI 澄清 JD 与评判标准", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/createPromptVersion", Description: "新建招聘 AI 提示词版本", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/importResume", Description: "导入简历并启动 AI 初筛", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/retryResumeAnalysis", Description: "重试简历 AI 初筛", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/confirmResumeIntake", Description: "确认初筛并创建候选人档案", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/submitStageAssessment", Description: "提交阶段评分并流转任务", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/suggestStageAssessment", Description: "使用所选模型生成面试分析草稿", ApiGroup: "招聘工作台", Method: "POST"},
		systemmodel.SysApi{Path: "/recruitment/transcribeRecording", Description: "使用用户选择的计费语音模型转写面试录音", ApiGroup: "招聘工作台", Method: "POST"},
	)
}
