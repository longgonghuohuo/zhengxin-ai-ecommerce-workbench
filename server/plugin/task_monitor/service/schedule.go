package service

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/constant"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/model/response"
	"go.uber.org/zap"
)

// ScheduleService 定时任务 DB CRUD + 动态注册到 asynq.Scheduler。
//
// 落地方式与 workflow 插件 trigger_scheduler 完全一致：
//   - DB 表 task_monitor_scheduled_tasks 是 source of truth；
//   - entry_id 字段保存 asynq.Scheduler.Register 返回的 entry id，用于增量同步；
//   - asynq.Scheduler 底层是 robfig/cron，运行态下 Register/Unregister 走 channel
//     热更，无需重启进程（已核实 v0.25.1 + cron v3.0.1）。
//
// 进程重启后 scheduler 内存为空但 DB 残留旧 entry_id，故 LoadAndRegisterAll 一律
// 重新 Register 并覆盖写回新 entry_id。
type ScheduleService struct {
	mu sync.Mutex
}

var (
	scheduleSvc  *ScheduleService
	scheduleOnce sync.Once
)

// GetScheduleService 单例
func GetScheduleService() *ScheduleService {
	scheduleOnce.Do(func() {
		scheduleSvc = &ScheduleService{}
	})
	return scheduleSvc
}

// LoadAndRegisterAll 启动时全量加载 DB 中 enabled 的定时任务并注册到 scheduler。
//
// 应在 plugin Register 阶段、initialize.Tasker() 完成之后调用。
func (s *ScheduleService) LoadAndRegisterAll() {
	if global.GVA_DB == nil {
		return
	}
	if global.GVA_ASYNQ_SCHEDULER == nil {
		global.GVA_LOG.Warn("task_monitor: asynq scheduler 未初始化，定时任务将不可用")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	var rows []model.ScheduledTask
	if err := global.GVA_DB.Where("enabled = ?", true).Find(&rows).Error; err != nil {
		global.GVA_LOG.Warn("task_monitor: 加载定时任务失败", zap.Error(err))
		return
	}

	for i := range rows {
		t := rows[i]
		entryID, err := registerToScheduler(t)
		if err != nil {
			global.GVA_LOG.Warn("task_monitor: 注册定时任务失败",
				zap.Uint("id", t.ID), zap.String("cron", t.Cron), zap.Error(err))
			continue
		}
		if err := global.GVA_DB.Model(&model.ScheduledTask{}).
			Where("id = ?", t.ID).
			Update("entry_id", entryID).Error; err != nil {
			global.GVA_LOG.Warn("task_monitor: 回写 entry_id 失败",
				zap.Uint("id", t.ID), zap.Error(err))
		}
	}
	global.GVA_LOG.Info("task_monitor: 定时任务调度器已加载", zap.Int("count", len(rows)))
}

// registerToScheduler 把单条定时任务注册到 asynq.Scheduler，返回 entry id。
func registerToScheduler(t model.ScheduledTask) (string, error) {
	if global.GVA_ASYNQ_SCHEDULER == nil {
		return "", errors.New("asynq scheduler 未初始化")
	}
	if !genericTaskActionAllowed(t.TaskType) {
		return "", errors.New("该任务类型不允许通过通用调度器执行")
	}
	queue := t.Queue
	if queue == "" {
		queue = "default"
	}
	task := asynq.NewTask(t.TaskType, []byte(t.Payload))
	entryID, err := global.GVA_ASYNQ_SCHEDULER.Register(
		t.Cron,
		task,
		asynq.Queue(queue),
		asynq.TaskID(fmt.Sprintf("task-monitor-scheduled-%d", t.ID)),
	)
	if err != nil {
		return "", fmt.Errorf("asynq register: %w", err)
	}
	return entryID, nil
}

// syncToScheduler 先注销旧 entry，再按当前状态决定是否重新注册。返回新的 entry id（禁用时为空）。
func (s *ScheduleService) syncToScheduler(t model.ScheduledTask) (string, error) {
	if global.GVA_ASYNQ_SCHEDULER == nil {
		return "", errors.New("asynq scheduler 未初始化")
	}
	if t.EntryID != "" {
		_ = global.GVA_ASYNQ_SCHEDULER.Unregister(t.EntryID)
	}
	if !t.Enabled {
		return "", nil
	}
	return registerToScheduler(t)
}

// List 返回所有定时任务（按创建时间倒序）。
func (s *ScheduleService) List() ([]model.ScheduledTask, error) {
	var rows []model.ScheduledTask
	if err := global.GVA_DB.Order("created_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].Payload = taskDiagnostic(rows[i].Payload, rows[i].TaskType)
	}
	return rows, nil
}

// Create 创建定时任务并同步到 scheduler。
func (s *ScheduleService) Create(req request.CreateScheduledTaskRequest) (*model.ScheduledTask, error) {
	if req.TaskType == "" || req.Cron == "" {
		return nil, errors.New("taskType 和 cron 不能为空")
	}
	if !genericTaskActionAllowed(req.TaskType) {
		return nil, errors.New("该任务类型不允许通过通用调度器执行")
	}
	if err := validateCron(req.Cron); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	queue := req.Queue
	if queue == "" {
		queue = "default"
	}

	t := model.ScheduledTask{
		Name:     req.Name,
		TaskType: req.TaskType,
		Cron:     req.Cron,
		Payload:  req.Payload,
		Queue:    queue,
		Enabled:  enabled,
		Remark:   req.Remark,
	}
	if err := global.GVA_DB.Create(&t).Error; err != nil {
		return nil, fmt.Errorf("创建定时任务失败: %w", err)
	}

	entryID, err := s.syncToScheduler(t)
	if err != nil {
		global.GVA_LOG.Warn("task_monitor: 新建定时任务注册 scheduler 失败", zap.Uint("id", t.ID), zap.Error(err))
	} else {
		t.EntryID = entryID
		_ = global.GVA_DB.Model(&model.ScheduledTask{}).Where("id = ?", t.ID).Update("entry_id", entryID).Error
	}
	return &t, nil
}

// Update 更新定时任务并重新同步 scheduler。
func (s *ScheduleService) Update(req request.UpdateScheduledTaskRequest) (*model.ScheduledTask, error) {
	if req.ID == 0 {
		return nil, errors.New("id 不能为空")
	}
	if !genericTaskActionAllowed(req.TaskType) {
		return nil, errors.New("该任务类型不允许通过通用调度器执行")
	}
	if req.Cron != "" {
		if err := validateCron(req.Cron); err != nil {
			return nil, err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	var t model.ScheduledTask
	if err := global.GVA_DB.First(&t, req.ID).Error; err != nil {
		return nil, fmt.Errorf("定时任务不存在: %w", err)
	}

	// 先注销旧 entry
	if t.EntryID != "" && global.GVA_ASYNQ_SCHEDULER != nil {
		_ = global.GVA_ASYNQ_SCHEDULER.Unregister(t.EntryID)
	}

	t.Name = req.Name
	t.TaskType = req.TaskType
	t.Cron = req.Cron
	t.Payload = req.Payload
	if req.Queue != "" {
		t.Queue = req.Queue
	}
	if req.Enabled != nil {
		t.Enabled = *req.Enabled
	}
	t.Remark = req.Remark

	newEntryID := ""
	if t.Enabled {
		var err error
		newEntryID, err = registerToScheduler(t)
		if err != nil {
			global.GVA_LOG.Warn("task_monitor: 更新定时任务注册 scheduler 失败", zap.Uint("id", t.ID), zap.Error(err))
		}
	}
	t.EntryID = newEntryID

	if err := global.GVA_DB.Model(&model.ScheduledTask{}).Where("id = ?", t.ID).Updates(map[string]interface{}{
		"name":      t.Name,
		"task_type": t.TaskType,
		"cron":      t.Cron,
		"payload":   t.Payload,
		"queue":     t.Queue,
		"enabled":   t.Enabled,
		"entry_id":  t.EntryID,
		"remark":    t.Remark,
	}).Error; err != nil {
		return nil, fmt.Errorf("更新定时任务失败: %w", err)
	}
	return &t, nil
}

// Delete 删除定时任务并注销 scheduler entry。
func (s *ScheduleService) Delete(id uint) error {
	if id == 0 {
		return errors.New("id 不能为空")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	var t model.ScheduledTask
	if err := global.GVA_DB.First(&t, id).Error; err != nil {
		return fmt.Errorf("定时任务不存在: %w", err)
	}
	if t.EntryID != "" && global.GVA_ASYNQ_SCHEDULER != nil {
		_ = global.GVA_ASYNQ_SCHEDULER.Unregister(t.EntryID)
	}
	if err := global.GVA_DB.Delete(&model.ScheduledTask{}, id).Error; err != nil {
		return fmt.Errorf("删除定时任务失败: %w", err)
	}
	return nil
}

// Toggle 启停定时任务并同步 scheduler。
func (s *ScheduleService) Toggle(id uint, enabled bool) (*model.ScheduledTask, error) {
	if id == 0 {
		return nil, errors.New("id 不能为空")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	var t model.ScheduledTask
	if err := global.GVA_DB.First(&t, id).Error; err != nil {
		return nil, fmt.Errorf("定时任务不存在: %w", err)
	}
	if enabled && !genericTaskActionAllowed(t.TaskType) {
		return nil, errors.New("该任务类型不允许通过通用调度器执行")
	}
	t.Enabled = enabled
	entryID, err := s.syncToScheduler(t)
	if err != nil {
		global.GVA_LOG.Warn("task_monitor: 启停定时任务同步 scheduler 失败", zap.Uint("id", t.ID), zap.Error(err))
	}
	t.EntryID = entryID
	if err := global.GVA_DB.Model(&model.ScheduledTask{}).Where("id = ?", t.ID).Updates(map[string]interface{}{
		"enabled":  t.Enabled,
		"entry_id": t.EntryID,
	}).Error; err != nil {
		return nil, fmt.Errorf("更新定时任务状态失败: %w", err)
	}
	return &t, nil
}

// ListLiveEntries 返回当前运行进程中「所有已注册」的定时任务（不止本平台 DB 管理的）。
//
// 关键点：各业务插件是在自己代码里直接调
// GVA_ASYNQ_SCHEDULER.Register 硬注册定时任务的，不会进本插件的 DB 表。要"看全部"，
// 必须用 asynq Inspector.SchedulerEntries() 直接读 Redis 里运行态 scheduler 的条目。
//
// Managed 字段：entry id 命中本平台 DB 表 entry_id 的标记为 true（可在本页编辑/启停），
// 其余为插件代码硬注册（只读，需改对应插件代码才能调整）。
func (s *ScheduleService) ListLiveEntries() ([]response.SchedulerEntryItem, error) {
	if global.GVA_ASYNQ_INSPECTOR == nil {
		return nil, errors.New("asynq inspector 未初始化")
	}

	entries, err := global.GVA_ASYNQ_INSPECTOR.SchedulerEntries()
	if err != nil {
		return nil, fmt.Errorf("读取定时任务失败: %w", err)
	}

	// 本平台 DB 管理的 entry_id 集合，用于标记 Managed
	managed := make(map[string]bool)
	if global.GVA_DB != nil {
		var rows []model.ScheduledTask
		if err := global.GVA_DB.Where("entry_id <> ''").Find(&rows).Error; err == nil {
			for i := range rows {
				if rows[i].EntryID != "" {
					managed[rows[i].EntryID] = true
				}
			}
		}
	}

	// 批量取各 task type 的「最近报错」记录（由任务中间件写入），按 type 关联到条目
	errByType := make(map[string]model.TaskError)
	if global.GVA_DB != nil {
		var errs []model.TaskError
		if err := global.GVA_DB.Find(&errs).Error; err == nil {
			for i := range errs {
				errByType[errs[i].TaskType] = errs[i]
			}
		}
	}

	out := make([]response.SchedulerEntryItem, 0, len(entries))
	for _, e := range entries {
		taskType := ""
		payload := ""
		if e.Task != nil {
			taskType = e.Task.Type()
			payload = string(e.Task.Payload())
		}
		meta := constant.Lookup(taskType)
		item := response.SchedulerEntryItem{
			EntryID:  e.ID,
			Spec:     e.Spec,
			Type:     taskType,
			TypeName: meta.Name,
			Plugin:   meta.Plugin,
			Payload:  taskDiagnostic(payload, taskType),
			Managed:  managed[e.ID],
		}
		if !e.Next.IsZero() {
			item.NextAt = e.Next.Unix()
		}
		if !e.Prev.IsZero() {
			item.PrevAt = e.Prev.Unix()
		}
		if te, ok := errByType[taskType]; ok {
			item.LastError = taskDiagnostic(te.LastError, taskType)
			item.FailCount = te.FailCount
			if te.LastErrorAt != nil {
				item.LastErrorAt = te.LastErrorAt.Unix()
			}
		}
		out = append(out, item)
	}
	return out, nil
}

// ClearTaskError 清除某个 task type 的报错记录（修复后用，让「最近报错」列恢复为「—」）。
func (s *ScheduleService) ClearTaskError(taskType string) error {
	if taskType == "" {
		return errors.New("task type 不能为空")
	}
	if global.GVA_DB == nil {
		return errors.New("数据库未初始化")
	}
	if err := global.GVA_DB.Where("task_type = ?", taskType).Delete(&model.TaskError{}).Error; err != nil {
		return fmt.Errorf("清除报错记录失败: %w", err)
	}
	return nil
}

// validateCron 校验 cron 表达式：直接借助 asynq.NewScheduler 内部用的 robfig/cron 解析能力，
// 这里用一次性 Register/Unregister 到一个临时 parser 不现实，改用轻量的字段数量+基本格式校验。
// asynq Register 在 cron 非法时会返回错误，真正非法的会在 syncToScheduler 阶段兜底报错。
func validateCron(spec string) error {
	if spec == "" {
		return errors.New("cron 表达式不能为空")
	}
	// 允许 @every / @daily 等宏，以及 5/6 段标准 cron。基本非空校验即可，
	// 详细合法性交由 asynq.Scheduler.Register 落地时校验。
	if len(spec) > 200 {
		return errors.New("cron 表达式过长")
	}
	return nil
}

// touchLastEnqueue best-effort 更新最近入队时间（可由 handler 调用，当前预留）。
func touchLastEnqueue(id uint) {
	now := time.Now()
	_ = global.GVA_DB.Model(&model.ScheduledTask{}).Where("id = ?", id).Update("last_enqueue_at", now).Error
}

var _ = touchLastEnqueue
