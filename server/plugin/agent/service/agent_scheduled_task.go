package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/sandbox"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// scheduledTaskService 周期任务(类 Claude Scheduled)：CRUD + 后台调度执行。
type scheduledTaskService struct{}

const scheduledTaskScanInterval = 30 * time.Second

// —— CRUD ——

// ListMine 我的周期任务列表(按创建时间倒序)。
func (s *scheduledTaskService) ListMine(c *gin.Context) ([]model.AgentScheduledTask, error) {
	uid := sys_utils.GetUserID(c)
	tenantID := sys_utils.GetTenantId(c)
	if tenantID == 0 {
		return nil, errors.New("缺少企业上下文")
	}
	var list []model.AgentScheduledTask
	err := global.GVA_DB.WithContext(c).
		Where("created_by = ? AND tenant_id = ?", uid, tenantID).
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}

// Save 创建/更新(ID>0 更新)。保存后重算 next_run_at。
func (s *scheduledTaskService) Save(c *gin.Context, info request.SaveScheduledTask) (*model.AgentScheduledTask, error) {
	uid := sys_utils.GetUserID(c)
	tenantID := sys_utils.GetTenantId(c)
	orgID := sys_utils.GetOrgId(c)
	if tenantID == 0 || orgID == 0 {
		return nil, errors.New("缺少企业或组织上下文")
	}
	agentUUID, err := uuid.Parse(strings.TrimSpace(info.AgentUUID))
	if err != nil {
		return nil, errors.New("agentUUID 不合法")
	}
	if info.Hour < 0 || info.Hour > 23 || info.Minute < 0 || info.Minute > 59 {
		return nil, errors.New("时间不合法")
	}
	st := strings.TrimSpace(info.ScheduleType)
	if st != "weekly" {
		st = "daily"
	}
	if info.Weekday < 0 || info.Weekday > 6 {
		info.Weekday = 1
	}

	var task model.AgentScheduledTask
	if info.ID > 0 {
		if err := global.GVA_DB.WithContext(c).
			Where("id = ? AND created_by = ? AND tenant_id = ?", info.ID, uid, tenantID).
			First(&task).Error; err != nil {
			return nil, errors.New("任务不存在")
		}
	} else {
		task.CreatedBy = uid
		task.TenantID = tenantID
		task.OrgID = orgID
	}
	task.Name = strings.TrimSpace(info.Name)
	task.Description = strings.TrimSpace(info.Description)
	task.AgentUUID = &agentUUID
	task.Prompt = info.Prompt
	task.ScheduleType = st
	task.Hour = info.Hour
	task.Minute = info.Minute
	task.Weekday = info.Weekday
	task.WorkDir = sanitizeWorkDir(info.WorkDir, tenantID)
	if info.Enabled != nil {
		task.Enabled = *info.Enabled
	} else if info.ID == 0 {
		task.Enabled = true
	}
	next := computeNextRun(&task, time.Now())
	task.NextRunAt = &next

	if err := global.GVA_DB.WithContext(c).Save(&task).Error; err != nil {
		return nil, err
	}
	// 留空 = 分配任务专属文件夹(需要 ID，创建后回填)
	if task.WorkDir == "" {
		task.WorkDir = fmt.Sprintf("/home/gem/tenants/%d/scheduled/task-%d", task.TenantID, task.ID)
		if err := global.GVA_DB.WithContext(c).Model(&model.AgentScheduledTask{}).
			Where("id = ?", task.ID).Update("work_dir", task.WorkDir).Error; err != nil {
			return nil, err
		}
	}
	return &task, nil
}

// sanitizeWorkDir 规范工作文件夹路径：只允许沙箱家目录下的绝对路径，防目录穿越。
func sanitizeWorkDir(p string, tenantID uint) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	p = strings.TrimSuffix(p, "/")
	tenantRoot := fmt.Sprintf("/home/gem/tenants/%d", tenantID)
	if tenantID == 0 || strings.Contains(p, "..") || strings.ContainsAny(p, "'\"`$\\\n") ||
		(p != tenantRoot && !strings.HasPrefix(p, tenantRoot+"/")) {
		return ""
	}
	return p
}

// Delete 删除我的任务(软删)。专属会话保留(历史可查)。
func (s *scheduledTaskService) Delete(c *gin.Context, id uint) error {
	uid := sys_utils.GetUserID(c)
	tenantID := sys_utils.GetTenantId(c)
	res := global.GVA_DB.WithContext(c).
		Where("id = ? AND created_by = ? AND tenant_id = ?", id, uid, tenantID).
		Delete(&model.AgentScheduledTask{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("任务不存在")
	}
	return nil
}

// MarkRead 清未读(打开任务会话时调用)。
func (s *scheduledTaskService) MarkRead(c *gin.Context, id uint) error {
	uid := sys_utils.GetUserID(c)
	return global.GVA_DB.WithContext(c).Model(&model.AgentScheduledTask{}).
		Where("id = ? AND created_by = ? AND tenant_id = ?", id, uid, sys_utils.GetTenantId(c)).
		Update("unread_count", 0).Error
}

// RunNow 立即运行一次(异步)，用于创建后验证效果。
func (s *scheduledTaskService) RunNow(c *gin.Context, id uint) error {
	uid := sys_utils.GetUserID(c)
	var task model.AgentScheduledTask
	if err := global.GVA_DB.WithContext(c).
		Where("id = ? AND created_by = ? AND tenant_id = ?", id, uid, sys_utils.GetTenantId(c)).
		First(&task).Error; err != nil {
		return errors.New("任务不存在")
	}
	if task.Running {
		return errors.New("任务正在运行中")
	}
	go s.execute(task.ID, model.TaskRunTriggerManual)
	return nil
}

// Detail 任务详情：任务 + 最近运行记录(History)。
func (s *scheduledTaskService) Detail(c *gin.Context, id uint) (*model.AgentScheduledTask, []model.AgentScheduledTaskRun, error) {
	uid := sys_utils.GetUserID(c)
	var task model.AgentScheduledTask
	if err := global.GVA_DB.WithContext(c).
		Where("id = ? AND created_by = ? AND tenant_id = ?", id, uid, sys_utils.GetTenantId(c)).
		First(&task).Error; err != nil {
		return nil, nil, errors.New("任务不存在")
	}
	runs := make([]model.AgentScheduledTaskRun, 0)
	if err := global.GVA_DB.WithContext(c).
		Where("task_id = ?", id).
		Order("started_at DESC").
		Limit(50).
		Find(&runs).Error; err != nil {
		return nil, nil, err
	}
	return &task, runs, nil
}

// —— 调度器 ——

// StartScheduler 启动后台调度：每 30s 扫描 enabled 且到期(next_run_at<=now)的任务并执行。
// 服务重启期间漏掉的运行会在启动后第一次扫描补跑一次(next_run_at 仍是过去)。
func (s *scheduledTaskService) StartScheduler() {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.GVA_LOG.Error("[scheduled-task] 调度器 panic 退出", zap.Any("recover", r))
			}
		}()
		// 启动清理：上次进程崩溃可能遗留 running=true，统一复位
		global.GVA_DB.Model(&model.AgentScheduledTask{}).Where("running = ?", true).Update("running", false)
		ticker := time.NewTicker(scheduledTaskScanInterval)
		defer ticker.Stop()
		for {
			<-ticker.C
			s.scanAndRun()
		}
	}()
	global.GVA_LOG.Info("[scheduled-task] 周期任务调度器已启动")
}

func (s *scheduledTaskService) scanAndRun() {
	var due []model.AgentScheduledTask
	if err := global.GVA_DB.
		Where("tenant_id IN (SELECT id FROM org_tenants WHERE deleted_at IS NULL AND status = ?)", "active").
		Where("enabled = ? AND running = ? AND next_run_at IS NOT NULL AND next_run_at <= ?", true, false, time.Now()).
		Limit(10).
		Find(&due).Error; err != nil {
		return
	}
	for _, t := range due {
		// 先推进 next_run_at + 置 running(乐观锁：仅当仍是待跑状态时更新成功)，防同任务重复触发
		next := computeNextRun(&t, time.Now())
		res := global.GVA_DB.Model(&model.AgentScheduledTask{}).
			Where("id = ? AND running = ?", t.ID, false).
			Updates(map[string]any{"next_run_at": next, "running": true})
		if res.Error != nil || res.RowsAffected == 0 {
			continue
		}
		go s.execute(t.ID, model.TaskRunTriggerSchedule)
	}
	// 到点但上一次仍在跑：推进 next_run_at 并记一条 skipped(对齐 Claude History 的 Skipped)
	var busy []model.AgentScheduledTask
	if err := global.GVA_DB.
		Where("tenant_id IN (SELECT id FROM org_tenants WHERE deleted_at IS NULL AND status = ?)", "active").
		Where("enabled = ? AND running = ? AND next_run_at IS NOT NULL AND next_run_at <= ?", true, true, time.Now()).
		Limit(10).
		Find(&busy).Error; err != nil {
		return
	}
	for _, t := range busy {
		next := computeNextRun(&t, time.Now())
		global.GVA_DB.Model(&model.AgentScheduledTask{}).
			Where("id = ?", t.ID).Update("next_run_at", next)
		now := time.Now()
		global.GVA_DB.Create(&model.AgentScheduledTaskRun{
			TaskID: t.ID, TriggerType: model.TaskRunTriggerSchedule,
			Status: model.TaskRunStatusSkipped, StartedAt: now, FinishedAt: &now,
			Error: "上一次运行未结束，本次跳过",
		})
	}
}

// execute 跑一次任务：记运行记录 → 确保专属会话存在 → RunBotChatTurn 无头执行 → 记结果+未读。
func (s *scheduledTaskService) execute(taskID uint, trigger string) {
	defer func() {
		if r := recover(); r != nil {
			global.GVA_LOG.Error("[scheduled-task] 执行 panic", zap.Uint("taskID", taskID), zap.Any("recover", r))
			global.GVA_DB.Model(&model.AgentScheduledTask{}).Where("id = ?", taskID).Update("running", false)
		}
	}()
	ctx := context.Background()
	var task model.AgentScheduledTask
	if err := global.GVA_DB.WithContext(ctx).
		Where("id = ? AND tenant_id IN (SELECT id FROM org_tenants WHERE deleted_at IS NULL AND status = ?)", taskID, "active").
		First(&task).Error; err != nil {
		return
	}
	// 标记 running(RunNow 路径未置位)
	global.GVA_DB.Model(&model.AgentScheduledTask{}).Where("id = ?", taskID).Update("running", true)
	// 运行记录(History)
	run := model.AgentScheduledTaskRun{
		TaskID: taskID, TriggerType: trigger,
		Status: model.TaskRunStatusRunning, StartedAt: time.Now(),
	}
	global.GVA_DB.WithContext(ctx).Create(&run)

	runErr := func() error {
		if _, err := orgService.RequirePositiveAIBalance(ctx, task.OrgID); err != nil {
			return err
		}
		sessionID, err := s.ensureSession(ctx, &task)
		if err != nil {
			return err
		}
		// 每次运行 = 在专属会话里追加一轮对话(带上次运行的历史，模型可做增量对比)
		prompt := fmt.Sprintf("[周期任务 %s 定时运行]\n%s", task.Name, task.Prompt)
		if task.WorkDir != "" {
			prompt += fmt.Sprintf(
				"\n\n[工作文件夹] %s ——如需产出文件(报告/HTML/数据等)请保存到该目录；同名文件在上一版基础上更新，保持文件名稳定。",
				task.WorkDir)
		}
		_, _, err = RunBotChatTurn(ctx, sessionID, prompt, nil)
		return err
	}()

	now := time.Now()
	updates := map[string]any{"running": false, "last_run_at": now}
	runUpdates := map[string]any{"finished_at": now}
	if runErr != nil {
		msg := runErr.Error()
		if len([]rune(msg)) > 480 {
			msg = string([]rune(msg)[:480])
		}
		updates["last_error"] = msg
		runUpdates["status"] = model.TaskRunStatusFailed
		runUpdates["error"] = msg
		global.GVA_LOG.Error("[scheduled-task] 运行失败", zap.Uint("taskID", taskID), zap.Error(runErr))
	} else {
		updates["last_error"] = ""
		updates["unread_count"] = gorm.Expr("unread_count + 1")
		runUpdates["status"] = model.TaskRunStatusSuccess
		global.GVA_LOG.Info("[scheduled-task] 运行成功", zap.Uint("taskID", taskID), zap.String("name", task.Name))
	}
	global.GVA_DB.Model(&model.AgentScheduledTask{}).Where("id = ?", taskID).Updates(updates)
	global.GVA_DB.Model(&model.AgentScheduledTaskRun{}).Where("id = ?", run.ID).Updates(runUpdates)
}

// CreateForUser 以指定用户身份创建定时任务(无 gin 上下文版，供对话工具 create_scheduled_task 使用)。
func (s *scheduledTaskService) CreateForUser(
	ctx context.Context, uid, tenantID, orgID uint, agentUUID uuid.UUID,
	name, description, prompt, scheduleType string, hour, minute, weekday int,
) (*model.AgentScheduledTask, error) {
	if uid == 0 || tenantID == 0 || orgID == 0 {
		return nil, errors.New("缺少企业用户上下文")
	}
	name = strings.TrimSpace(name)
	if name == "" || strings.TrimSpace(prompt) == "" {
		return nil, errors.New("任务名称与指令不能为空")
	}
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return nil, errors.New("时间不合法")
	}
	if scheduleType != "weekly" {
		scheduleType = "daily"
	}
	if weekday < 0 || weekday > 6 {
		weekday = 1
	}
	task := model.AgentScheduledTask{
		Name: name, Description: strings.TrimSpace(description),
		AgentUUID: &agentUUID, Prompt: prompt,
		ScheduleType: scheduleType, Hour: hour, Minute: minute, Weekday: weekday,
		Enabled: true, CreatedBy: uid, TenantID: tenantID, OrgID: orgID,
	}
	next := computeNextRun(&task, time.Now())
	task.NextRunAt = &next
	if err := global.GVA_DB.WithContext(ctx).Create(&task).Error; err != nil {
		return nil, err
	}
	task.WorkDir = fmt.Sprintf("/home/gem/tenants/%d/scheduled/task-%d", tenantID, task.ID)
	if err := global.GVA_DB.WithContext(ctx).Model(&model.AgentScheduledTask{}).
		Where("id = ?", task.ID).Update("work_dir", task.WorkDir).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

// WorkFiles 列出任务工作文件夹下的文件(需沙箱在线；未配置/离线返回空列表不报错)。
func (s *scheduledTaskService) WorkFiles(c *gin.Context, id uint) ([]response.ScheduledTaskWorkFile, error) {
	uid := sys_utils.GetUserID(c)
	var task model.AgentScheduledTask
	if err := global.GVA_DB.WithContext(c).
		Where("id = ? AND created_by = ? AND tenant_id = ?", id, uid, sys_utils.GetTenantId(c)).
		First(&task).Error; err != nil {
		return nil, errors.New("任务不存在")
	}
	files := make([]response.ScheduledTaskWorkFile, 0)
	if task.WorkDir == "" {
		return files, nil
	}
	client := taskSandboxClient(c, &task)
	if client == nil {
		return files, nil // 沙箱未配置：文件夹能力静默降级
	}
	// sanitizeWorkDir 已禁引号/反引号/$，单引号包裹即安全
	cmd := fmt.Sprintf("cd '%s' 2>/dev/null && stat -c '%%n|%%s|%%Y' * 2>/dev/null; true", task.WorkDir)
	res, err := client.Shell(c, cmd, "")
	if err != nil {
		return files, nil // 沙箱离线同样降级为空
	}
	for _, line := range strings.Split(res.Data.Output, "\n") {
		parts := strings.Split(strings.TrimSpace(line), "|")
		if len(parts) != 3 || parts[0] == "" {
			continue
		}
		var f response.ScheduledTaskWorkFile
		f.Name = parts[0]
		fmt.Sscanf(parts[1], "%d", &f.Size)
		fmt.Sscanf(parts[2], "%d", &f.ModTime)
		files = append(files, f)
	}
	return files, nil
}

// WorkFileURL 取回工作文件夹内单个文件并转存七牛，返回可预览/下载的公开 URL。
func (s *scheduledTaskService) WorkFileURL(c *gin.Context, id uint, name string) (string, error) {
	uid := sys_utils.GetUserID(c)
	var task model.AgentScheduledTask
	if err := global.GVA_DB.WithContext(c).
		Where("id = ? AND created_by = ? AND tenant_id = ?", id, uid, sys_utils.GetTenantId(c)).
		First(&task).Error; err != nil {
		return "", errors.New("任务不存在")
	}
	name = strings.TrimSpace(name)
	if name == "" || strings.ContainsAny(name, "/\\'\"`$\n") || strings.Contains(name, "..") {
		return "", errors.New("文件名不合法")
	}
	if task.WorkDir == "" {
		return "", errors.New("任务无工作文件夹")
	}
	client := taskSandboxClient(c, &task)
	if client == nil {
		return "", errors.New("沙箱未配置")
	}
	data, err := client.DownloadFileBytes(c, task.WorkDir+"/"+name)
	if err != nil {
		return "", err
	}
	ext := ""
	if i := strings.LastIndex(name, "."); i >= 0 {
		ext = name[i:]
	}
	return sandbox.UploadBytes(c, data, ext)
}

// taskSandboxClient 任务对应的沙箱实例(按专属会话粘性；无会话回落默认实例)。
func taskSandboxClient(ctx context.Context, task *model.AgentScheduledTask) *sandbox.Client {
	sid := ""
	if task.SessionID != nil {
		sid = task.SessionID.String()
	}
	return sandbox.ForSession(ctx, sid)
}

// ensureSession 取/建任务专属会话(绑定任务 agent，标题=任务名)。
func (s *scheduledTaskService) ensureSession(ctx context.Context, task *model.AgentScheduledTask) (string, error) {
	if task.SessionID != nil {
		// 会话可能被用户删除(软删)，删了就重建
		var cnt int64
		if err := global.GVA_DB.WithContext(ctx).Model(&model.AgentSession{}).
			Where("session_id = ? AND tenant_id = ?", task.SessionID, task.TenantID).Count(&cnt).Error; err != nil {
			return "", err
		}
		if cnt > 0 {
			return task.SessionID.String(), nil
		}
	}
	if task.AgentUUID == nil {
		return "", errors.New("任务未绑定 agent")
	}
	sid := uuid.New()
	title := "⏰ " + task.Name
	sess := model.AgentSession{
		SessionID: &sid,
		AgentUUID: task.AgentUUID,
		Title:     &title,
		CreatedBy: &task.CreatedBy,
		TenantID:  &task.TenantID,
		OrgID:     &task.OrgID,
	}
	if err := global.GVA_DB.WithContext(ctx).Create(&sess).Error; err != nil {
		return "", err
	}
	task.SessionID = &sid
	if err := global.GVA_DB.WithContext(ctx).Model(&model.AgentScheduledTask{}).
		Where("id = ?", task.ID).Update("session_id", sid).Error; err != nil {
		return "", err
	}
	return sid.String(), nil
}

// computeNextRun 计算 after 之后的下一次运行时间(服务器本地时区)。
func computeNextRun(t *model.AgentScheduledTask, after time.Time) time.Time {
	next := time.Date(after.Year(), after.Month(), after.Day(), t.Hour, t.Minute, 0, 0, after.Location())
	switch t.ScheduleType {
	case "weekly":
		// 推到目标 weekday
		diff := (t.Weekday - int(next.Weekday()) + 7) % 7
		next = next.AddDate(0, 0, diff)
		if !next.After(after) {
			next = next.AddDate(0, 0, 7)
		}
	default: // daily
		if !next.After(after) {
			next = next.AddDate(0, 0, 1)
		}
	}
	return next
}
