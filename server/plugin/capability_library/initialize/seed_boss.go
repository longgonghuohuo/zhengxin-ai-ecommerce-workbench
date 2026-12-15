package initialize

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"

const bossSeedAssetSource = `人事与组织~招聘筛选~BOSS知识IP人才筛选Skill~skill~基于确认后的JD对BOSS候选人做去重、证据化筛选、邀约草稿和人工发送队列准备~岗位JD、岗位标准、目标岗位、候选人数、shortlist数量、私有输出目录、阶段授权~候选人台账、评分结果、个性化邀约草稿、人工发送队列~人事,BOSS招聘,知识IP,候选人筛选`

var bossSeedExtensions = map[string]xiaohongshuSeedExtension{
	"BOSS知识IP人才筛选Skill": {
		PrimaryCategory:   "人事招聘",
		SecondaryCategory: "内容岗位筛选",
		InternalNote:      "",
		Files: []model.CapabilityFile{
			{Path: "references/role-standard.md", Content: bossRoleStandard},
			{Path: "references/manual-send-contract.md", Content: bossManualSendContract},
		},
	},
}

var bossPromptOverrides = map[string]string{
	"BOSS知识IP人才筛选Skill": bossSkillMasterContent,
}

const bossSkillMasterContent = `---
name: boss-screen-knowledge-ip-candidates
description: Build an evidence-based BOSS Zhipin candidate pipeline for a confirmed psychology or knowledge-IP short-video director role.
---

# BOSS Knowledge-IP Candidate Screening

## Read first

Read references/role-standard.md before opening BOSS.
Read references/manual-send-contract.md before preparing or checking a send queue.
Treat BOSS as the live source of truth. Treat local files as a private cache and audit trail.

## Required inputs

- A user-confirmed JD and role standard.
- One specific BOSS job.
- A requested number of unique resumes.
- A requested shortlist size.
- A private local output directory.
- Explicit stage authorization.

Use three independent stage authorizations:

1. capture: read BOSS and save resumes only.
2. screen: score saved resumes and draft messages offline.
3. handoff: build a paste-ready queue for a human operator.

Do not infer authorization for a later stage from an earlier one.
This Skill never performs unattended external sending and does not click Send through ToDesk.

## Safety boundaries

- Use only job-relevant professional evidence.
- Never score protected or sensitive traits.
- Use screening only to decide whether to begin a conversation.
- Stop on CAPTCHA, authentication requests, rate limits, abnormal warnings, paid upsells, job mismatch, ambiguous identity, or unresolved duplicate status.
- Do not alter the job, account settings, default greeting, permissions, or formal business data.
- Do not save credentials, private contact details, or resumes to Git, cloud storage, chat, or long-term memory.

## Stage 1: capture resumes only

Verify the live job and exact filters, then build a duplicate registry.
Capture only unique resumes whose candidate-level dedupe status is clear.
Save resume evidence, structured summaries, and reliable reopen locators.
End Stage 1 with no external message sent.

## Stage 2: screen and draft offline

Score every captured resume against the confirmed role standard.
Bind every point to resume evidence.
Mark missing facts as unknown.
Keep reported metrics labeled as candidate-reported until verified.
Select only candidates who pass the direct-invite gates.
Prepare one concise evidence-grounded outreach draft per selected candidate.
The hiring owner must explicitly approve each draft before handoff.

## Stage 3: prepare a manual send packet

Build the queue only after approved drafts exist.
The queue verifies eligibility, approval, dedupe status, and reopen locators.
Hand the packet to a human operator for manual sending.
Immediately before each paste, the operator must re-open the exact candidate, recheck duplicate status, and stop on any changed state.

## Optional readback audit

After a human sends messages, record the result in send_log.csv.
Mark a message as sent only when the exact personalized text appears as a sent chat bubble and screenshot evidence has been saved.

## Report

Report separately:

- Job-level duplicate-history coverage.
- Captured and unique resume counts.
- Score ranking, evidence coverage, unknowns, and exceptions.
- Approved drafts and manual queue status.
- Human-send readback status, if available.
- Platform blockers and any stage not authorized or not validated.`

const bossRoleStandard = `# Psychology and knowledge-IP short-video director standard v1.0

## Confirmed role

Hire an execution-level, integrated content operator who can translate professional psychology or knowledge content into clear, trustworthy short videos; independently plan, script, shoot, and edit; grow an account with data; and support live-stream content.

Duty balance:

- Content production: 55%
- Account operations: 30%
- Live-stream work: 15%

Successful account incubation is close to mandatory. Psychology education is not mandatory; accurate knowledge translation and trust-building matter more.

## Job facts

- Location: Hangzhou
- Salary: 12K-24K
- Education: full-time bachelor or above
- Experience: 1-3 years

## Search keyword rings

### Ring 1: direct experience

- 心理学内容编导
- 心理或情感类短视频运营
- 知识类IP编导
- 专家IP运营
- 创始人IP编导
- 知识付费内容运营
- 人物IP孵化
- 口播或访谈类编导

### Ring 2: transferable high-trust knowledge verticals

- 家庭教育
- 亲子教育
- 个人成长
- 女性成长
- 健康科普
- 法律或财经知识内容
- 教育培训
- 专业服务类IP

### Ring 3: strong incubation outside the target vertical

- IP孵化
- 0-1起号
- 人物IP
- 专家IP
- 观点提炼
- 知识口播
- 访谈
- 选题库
- 爆款复盘
- 完播率
- 互动率
- 涨粉
- 评论区运营
- 投流
- 直播引流
- 直播切片
- 私域线索
- 咨询转化

## Hard gates

- Full-time bachelor or above
- 1-3 years of relevant experience
- Salary expectation overlaps 12K-24K
- Hangzhou and availability fit
- At least one complete short-video project with planning and production evidence

Use clear, conflict, or unknown. Unknown is not clear.

## 100-point screening rubric

- knowledge_translation: 15
- topic_script: 15
- production: 15
- creativity: 10
- incubation: 20
- data_operations: 10
- live_planning: 8
- live_reuse: 7

Content production score is the sum of knowledge_translation, topic_script, production, and creativity, with a maximum of 55.

## Evidence caps

- Account, period, candidate role, and quantitative outcome: up to 100 percent of the field.
- Clear project and role without outcomes: up to 70 percent.
- Self-description only: up to 40 percent.
- No evidence: 0 points plus unknown.

Treat all resume metrics as candidate-reported until verified.

## Direct-invite gates

- Total score greater than 60
- Content production at least 30 out of 55
- Incubation at least 12 out of 20
- Dedupe status clear
- No confirmed hard-gate conflict
- Not in the exception list

## Outreach style

Use 80-140 Chinese characters when practical.
Mention one or two concrete resume facts, explain why they connect to the role, and invite an equal conversation.
Avoid flattery, generic mass-mail language, unverified company claims, protected traits, urgency pressure, or implied offers.`

const bossManualSendContract = `# Manual send contract

Use this contract only after capture and screening have passed validation.

## Separation of responsibilities

- The Agent prepares evidence, ranking, message drafts, and a deterministic queue.
- The hiring owner approves each draft.
- A human operator performs the final BOSS actions.
- The Agent may audit saved readback evidence but does not type or click Send through ToDesk under this Skill.

## Queue eligibility

Require all of the following before adding a candidate to send_queue.csv:

- Candidate-level dedupe status is clear.
- Total score is greater than 60.
- Content score is at least 30 out of 55.
- Incubation score is at least 12 out of 20.
- Hard-gate status is clear.
- Exception reason is empty.
- Draft approval status is yes.
- A reliable reopen locator and high-signal fingerprint exist.

## Manual preflight

For each queue row, in rank order:

1. Open the exact job.
2. Reopen the candidate using the stored ID, URL, or locator.
3. Match the stored fingerprint to the live profile.
4. Check current-job chat and inbound status.
5. Continue only when the live page still explicitly shows a fresh-contact state.
6. Copy the approved draft without editing its meaning.
7. Account for any platform default greeting before clicking 打招呼.
8. Paste the approved personalized text and send once.
9. Confirm the exact text appears as a sent chat bubble.
10. Save a screenshot and update send_log.csv immediately.

Stop on identity ambiguity, 已沟通, 继续沟通, an inbound marker, paid upsell, CAPTCHA, authentication request, warning, or missing readback.

## Send-log states

- sent: exact personalized bubble is visible and evidence exists.
- failed: the platform clearly rejected or did not send the message.
- unknown: the action occurred but target-side state cannot be confirmed.
- skipped_duplicate: preflight found prior contact or inbound application.
- skipped_changed: profile, job, approval, or eligibility changed.

Never retry an unknown row until the current chat is inspected.
Never click 打招呼 twice to recover from a missing personalized message.`
