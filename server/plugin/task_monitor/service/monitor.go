package service

import (
	"errors"
	"fmt"
	"sort"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/constant"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/model/response"
)

// MonitorService 封装 global.GVA_ASYNQ_INSPECTOR，提供队列总览/任务列表/详情/操作能力。
//
// 本服务不持有任何状态，所有数据均实时读自 Redis（经 asynq Inspector）。
type MonitorService struct{}

var errInspectorNil = errors.New("asynq inspector 未初始化")

// 已知队列优先级顺序（与 initialize/task.go 的 Queues 配置一致）
var knownQueueOrder = map[string]int{"critical": 0, "default": 1, "low": 2}

func (s *MonitorService) inspector() (*asynq.Inspector, error) {
	if global.GVA_ASYNQ_INSPECTOR == nil {
		return nil, errInspectorNil
	}
	return global.GVA_ASYNQ_INSPECTOR, nil
}

// GetQueueOverview 返回所有队列的指标总览。
func (s *MonitorService) GetQueueOverview() (response.QueueOverview, error) {
	insp, err := s.inspector()
	if err != nil {
		return response.QueueOverview{}, err
	}

	queues, err := insp.Queues()
	if err != nil {
		return response.QueueOverview{}, err
	}

	// 按已知优先级排序，其余按字母序追加在后
	sort.Slice(queues, func(i, j int) bool {
		pi, oki := knownQueueOrder[queues[i]]
		pj, okj := knownQueueOrder[queues[j]]
		if oki && okj {
			return pi < pj
		}
		if oki != okj {
			return oki
		}
		return queues[i] < queues[j]
	})

	out := response.QueueOverview{Queues: make([]response.QueueStat, 0, len(queues))}
	for _, q := range queues {
		info, err := insp.GetQueueInfo(q)
		if err != nil {
			// 单队列失败不阻塞整体
			out.Queues = append(out.Queues, response.QueueStat{Queue: q})
			continue
		}
		out.Queues = append(out.Queues, toQueueStat(info))
	}
	return out, nil
}

func toQueueStat(info *asynq.QueueInfo) response.QueueStat {
	return response.QueueStat{
		Queue:          info.Queue,
		Size:           info.Size,
		Active:         info.Active,
		Pending:        info.Pending,
		Scheduled:      info.Scheduled,
		Retry:          info.Retry,
		Archived:       info.Archived,
		Completed:      info.Completed,
		Processed:      info.Processed,
		Failed:         info.Failed,
		ProcessedTotal: info.ProcessedTotal,
		FailedTotal:    info.FailedTotal,
		Paused:         info.Paused,
		LatencyMs:      info.Latency.Milliseconds(),
		MemoryUsage:    info.MemoryUsage,
	}
}

// ListTasks 按队列 + 状态分页查询任务。
func (s *MonitorService) ListTasks(queue, state string, page, pageSize int) (response.TaskListResult, error) {
	insp, err := s.inspector()
	if err != nil {
		return response.TaskListResult{}, err
	}
	if queue == "" {
		return response.TaskListResult{}, errors.New("queue 不能为空")
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	opts := []asynq.ListOption{asynq.Page(page), asynq.PageSize(pageSize)}

	var (
		tasks []*asynq.TaskInfo
		total int
	)

	info, infoErr := insp.GetQueueInfo(queue)

	switch state {
	case "active":
		tasks, err = insp.ListActiveTasks(queue, opts...)
		if infoErr == nil {
			total = info.Active
		}
	case "pending":
		tasks, err = insp.ListPendingTasks(queue, opts...)
		if infoErr == nil {
			total = info.Pending
		}
	case "scheduled":
		tasks, err = insp.ListScheduledTasks(queue, opts...)
		if infoErr == nil {
			total = info.Scheduled
		}
	case "retry":
		tasks, err = insp.ListRetryTasks(queue, opts...)
		if infoErr == nil {
			total = info.Retry
		}
	case "archived":
		tasks, err = insp.ListArchivedTasks(queue, opts...)
		if infoErr == nil {
			total = info.Archived
		}
	case "completed":
		tasks, err = insp.ListCompletedTasks(queue, opts...)
		if infoErr == nil {
			total = info.Completed
		}
	default:
		return response.TaskListResult{}, errors.New("不支持的任务状态: " + state)
	}
	if err != nil {
		return response.TaskListResult{}, err
	}

	list := make([]response.TaskItem, 0, len(tasks))
	for _, t := range tasks {
		list = append(list, toTaskItem(t))
	}

	return response.TaskListResult{
		List:     list,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

// GetTaskDetail 返回单个任务详情。
func (s *MonitorService) GetTaskDetail(queue, taskID string) (response.TaskItem, error) {
	insp, err := s.inspector()
	if err != nil {
		return response.TaskItem{}, err
	}
	if queue == "" || taskID == "" {
		return response.TaskItem{}, errors.New("queue 和 taskId 不能为空")
	}
	info, err := insp.GetTaskInfo(queue, taskID)
	if err != nil {
		return response.TaskItem{}, err
	}
	return toTaskItem(info), nil
}

func toTaskItem(t *asynq.TaskInfo) response.TaskItem {
	meta := constant.Lookup(t.Type)
	item := response.TaskItem{
		ID:         t.ID,
		Queue:      t.Queue,
		Type:       t.Type,
		TypeName:   meta.Name,
		Plugin:     meta.Plugin,
		State:      t.State.String(),
		Payload:    taskDiagnostic(string(t.Payload), t.Type),
		MaxRetry:   t.MaxRetry,
		Retried:    t.Retried,
		LastErr:    taskDiagnostic(t.LastErr, t.Type),
		Result:     taskDiagnostic(string(t.Result), t.Type),
		IsOrphaned: t.IsOrphaned,
	}
	if !t.LastFailedAt.IsZero() {
		item.LastFailedAt = t.LastFailedAt.Unix()
	}
	if !t.NextProcessAt.IsZero() {
		item.NextProcessAt = t.NextProcessAt.Unix()
	}
	if !t.CompletedAt.IsZero() {
		item.CompletedAt = t.CompletedAt.Unix()
	}
	return item
}

// RunTask 立即重跑一个 scheduled/retry/archived 任务（移入 pending）。
func (s *MonitorService) RunTask(queue, taskID string) error {
	insp, err := s.inspector()
	if err != nil {
		return err
	}
	if queue == "" || taskID == "" {
		return errors.New("queue 和 taskId 不能为空")
	}
	info, err := insp.GetTaskInfo(queue, taskID)
	if err != nil {
		return err
	}
	if !genericTaskActionAllowed(info.Type) {
		return errors.New("该任务不允许通过通用监控器重放")
	}
	return insp.RunTask(queue, taskID)
}

// DeleteTask 删除一个任务。
func (s *MonitorService) DeleteTask(queue, taskID string) error {
	insp, err := s.inspector()
	if err != nil {
		return err
	}
	if queue == "" || taskID == "" {
		return errors.New("queue 和 taskId 不能为空")
	}
	return insp.DeleteTask(queue, taskID)
}

// ArchiveTask 归档一个任务。
func (s *MonitorService) ArchiveTask(queue, taskID string) error {
	insp, err := s.inspector()
	if err != nil {
		return err
	}
	if queue == "" || taskID == "" {
		return errors.New("queue 和 taskId 不能为空")
	}
	return insp.ArchiveTask(queue, taskID)
}

// CancelTask 取消一个正在运行（active）的任务。注意 CancelProcessing 只需 taskID。
func (s *MonitorService) CancelTask(taskID string) error {
	insp, err := s.inspector()
	if err != nil {
		return err
	}
	if taskID == "" {
		return errors.New("taskId 不能为空")
	}
	return insp.CancelProcessing(taskID)
}

// BatchAction 按 queue + state 批量操作，返回受影响数量。
//
// action 取值：delete-all / archive-all / run-all。
func (s *MonitorService) BatchAction(queue, state, action string) (int, error) {
	insp, err := s.inspector()
	if err != nil {
		return 0, err
	}
	if queue == "" {
		return 0, errors.New("queue 不能为空")
	}

	switch action {
	case "delete-all":
		return s.deleteAll(insp, queue, state)
	case "archive-all":
		return s.archiveAll(insp, queue, state)
	case "run-all":
		// A bulk inspector operation cannot enforce per-task idempotency or billing safety.
		return 0, errors.New("已禁用通用批量重放，请使用任务所属业务的幂等恢复流程")
	default:
		return 0, errors.New("不支持的批量操作: " + action)
	}
}

func (s *MonitorService) deleteAll(insp *asynq.Inspector, queue, state string) (int, error) {
	switch state {
	case "pending":
		return insp.DeleteAllPendingTasks(queue)
	case "scheduled":
		return insp.DeleteAllScheduledTasks(queue)
	case "retry":
		return insp.DeleteAllRetryTasks(queue)
	case "archived":
		return insp.DeleteAllArchivedTasks(queue)
	case "completed":
		return insp.DeleteAllCompletedTasks(queue)
	default:
		return 0, errors.New("delete-all 不支持的状态: " + state)
	}
}

func (s *MonitorService) archiveAll(insp *asynq.Inspector, queue, state string) (int, error) {
	switch state {
	case "pending":
		return insp.ArchiveAllPendingTasks(queue)
	case "scheduled":
		return insp.ArchiveAllScheduledTasks(queue)
	case "retry":
		return insp.ArchiveAllRetryTasks(queue)
	default:
		return 0, errors.New("archive-all 不支持的状态: " + state)
	}
}

func (s *MonitorService) runAll(insp *asynq.Inspector, queue, state string) (int, error) {
	switch state {
	case "scheduled":
		return insp.RunAllScheduledTasks(queue)
	case "retry":
		return insp.RunAllRetryTasks(queue)
	case "archived":
		return insp.RunAllArchivedTasks(queue)
	default:
		return 0, errors.New("run-all 不支持的状态: " + state)
	}
}

// ListServers 返回所有存活的 asynq worker 服务进程信息。
// 无活跃 server 时返回空切片（len==0 表示没有存活 worker）。
func (s *MonitorService) ListServers() ([]response.ServerInfoItem, error) {
	insp, err := s.inspector()
	if err != nil {
		return nil, err
	}
	servers, err := insp.Servers()
	if err != nil {
		return nil, fmt.Errorf("查询 worker 服务失败: %w", err)
	}
	out := make([]response.ServerInfoItem, 0, len(servers))
	for _, srv := range servers {
		out = append(out, toServerInfoItem(srv))
	}
	return out, nil
}

func toServerInfoItem(srv *asynq.ServerInfo) response.ServerInfoItem {
	item := response.ServerInfoItem{
		ID:             srv.ID,
		Host:           srv.Host,
		PID:            srv.PID,
		Concurrency:    srv.Concurrency,
		Queues:         srv.Queues,
		StrictPriority: srv.StrictPriority,
		Status:         srv.Status,
		ActiveWorkers:  len(srv.ActiveWorkers),
	}
	if !srv.Started.IsZero() {
		item.StartedAt = srv.Started.Unix()
	}
	return item
}

// PauseQueue 暂停一个队列。
func (s *MonitorService) PauseQueue(queue string) error {
	insp, err := s.inspector()
	if err != nil {
		return err
	}
	if queue == "" {
		return errors.New("queue 不能为空")
	}
	if err := insp.PauseQueue(queue); err != nil {
		return fmt.Errorf("暂停队列失败: %w", err)
	}
	return nil
}

// UnpauseQueue 恢复一个队列。
func (s *MonitorService) UnpauseQueue(queue string) error {
	insp, err := s.inspector()
	if err != nil {
		return err
	}
	if queue == "" {
		return errors.New("queue 不能为空")
	}
	if err := insp.UnpauseQueue(queue); err != nil {
		return fmt.Errorf("恢复队列失败: %w", err)
	}
	return nil
}

// EnqueueNow 立即入队一次指定 type 的任务，返回新任务信息。
// payload 可空；queue 可空时入 default 队列。
func (s *MonitorService) EnqueueNow(taskType, payload, queue string) (response.EnqueueNowResult, error) {
	if global.GVA_ASYNQ_CLIENT == nil {
		return response.EnqueueNowResult{}, errors.New("asynq client 未初始化")
	}
	if taskType == "" {
		return response.EnqueueNowResult{}, errors.New("type 不能为空")
	}
	if !genericTaskActionAllowed(taskType) {
		return response.EnqueueNowResult{}, errors.New("该任务不允许通过通用监控器入队")
	}

	task := asynq.NewTask(taskType, []byte(payload))

	opts := make([]asynq.Option, 0, 1)
	if queue != "" {
		opts = append(opts, asynq.Queue(queue))
	}

	info, err := global.GVA_ASYNQ_CLIENT.Enqueue(task, opts...)
	if err != nil {
		return response.EnqueueNowResult{}, fmt.Errorf("入队失败: %w", err)
	}
	return response.EnqueueNowResult{
		TaskID: info.ID,
		Queue:  info.Queue,
		State:  info.State.String(),
	}, nil
}

// ListTaskTypes 返回 task type 注册中心元数据，按 type 字符串排序。
func (s *MonitorService) ListTaskTypes() []response.TaskTypeMeta {
	metas := constant.List()
	sort.Slice(metas, func(i, j int) bool { return metas[i].Type < metas[j].Type })
	return metas
}
