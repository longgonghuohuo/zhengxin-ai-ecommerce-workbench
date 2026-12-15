package initialize

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common"
	"go.uber.org/zap"
)

// Tasker 初始化 Asynq 任务队列服务
func Tasker() {
	global.GVA_LOG.Info("🔌 [Asynq] 开始初始化...")

	// 1. 从系统配置中获取 Redis 连接信息
	redisOpt := asynq.RedisClientOpt{
		Addr:     global.GVA_CONFIG.Redis.Addr,
		Password: global.GVA_CONFIG.Redis.Password,
		DB:       global.GVA_CONFIG.Redis.DB,
	}

	// 2. 初始化 Client (用于任务调度)
	global.GVA_ASYNQ_CLIENT = asynq.NewClient(redisOpt)

	// 3. 初始化 ServeMux (用于任务处理器注册)
	global.GVA_ASYNQ_MUX = asynq.NewServeMux()
	registerAsynqMiddlewares()

	// 4. 初始化 Scheduler (用于周期性任务调度)
	schedulerOpts := &asynq.SchedulerOpts{
		Location: time.Local,
		EnqueueErrorHandler: func(task *asynq.Task, opts []asynq.Option, err error) {
			global.GVA_LOG.Error("[Asynq] 任务入队失败",
				zap.String("task_type", task.Type()),
				zap.Error(err))
		},
	}
	global.GVA_ASYNQ_SCHEDULER = asynq.NewScheduler(redisOpt, schedulerOpts)

	// 5. 初始化 Inspector (用于任务查询和取消)
	global.GVA_ASYNQ_INSPECTOR = asynq.NewInspector(redisOpt)

	// 6. 初始化 Server (内部使用,不暴露到 global)
	serverConfig := asynq.Config{
		Concurrency: 10, // 并发处理任务数
		Queues: map[string]int{
			"critical": 6,
			"default":  3,
			"low":      1,
		},
		ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
			taskID := "unknown"
			if id, ok := asynq.GetTaskID(ctx); ok {
				taskID = id
			} else if rw := task.ResultWriter(); rw != nil {
				taskID = rw.TaskID()
			}
			global.GVA_LOG.Error("[Asynq] 任务执行失败",
				zap.String("task_type", task.Type()),
				zap.String("task_id", taskID),
				zap.Error(err))
		}),
	}
	asynqServer := asynq.NewServer(redisOpt, serverConfig)

	global.GVA_LOG.Info("✅ [Asynq] 初始化完成",
		zap.String("redis", global.GVA_CONFIG.Redis.Addr),
		zap.Int("concurrency", 10))

	// 7. 注册系统任务
	registerSystemTasks()

	// 8. 启动 Asynq 服务
	go startAsynqServices(asynqServer)
}

func registerAsynqMiddlewares() {
	if global.GVA_ASYNQ_MUX == nil {
		return
	}

	global.GVA_ASYNQ_MUX.Use(func(next asynq.Handler) asynq.Handler {
		return asynq.HandlerFunc(func(ctx context.Context, task *asynq.Task) error {
			defer func() {
				if r := recover(); r != nil {
					taskID := "unknown"
					if id, ok := asynq.GetTaskID(ctx); ok {
						taskID = id
					} else if rw := task.ResultWriter(); rw != nil {
						taskID = rw.TaskID()
					}

					global.GVA_LOG.Error("[Asynq] 任务发生 panic",
						zap.String("task_type", task.Type()),
						zap.String("task_id", taskID),
						zap.String("panic_type", fmt.Sprintf("%T", r)),
						zap.ByteString("stack", debug.Stack()))

					panic(r)
				}
			}()

			return next.ProcessTask(ctx, task)
		})
	})
}

// registerSystemTasks 注册系统级任务
func registerSystemTasks() {
	// 1. 注册清理表任务处理器
	global.GVA_ASYNQ_MUX.HandleFunc(TypeClearTable, HandleClearTableTask)

	// 2. 注册周期性清理任务：每天凌晨3点执行
	clearTask := asynq.NewTask(TypeClearTable, nil)
	_, err := global.GVA_ASYNQ_SCHEDULER.Register("0 3 * * *", clearTask)
	if err != nil {
		global.GVA_LOG.Error("[Asynq] 注册周期性清理任务失败", zap.Error(err))
	}
}

// startAsynqServices 启动 Asynq 服务
func startAsynqServices(asynqServer *asynq.Server) {
	// 启动周期性任务调度器 (非阻塞)
	go func() {
		if err := global.GVA_ASYNQ_SCHEDULER.Run(); err != nil {
			global.GVA_LOG.Error("[Asynq] 调度器启动失败", zap.Error(err))
		}
	}()

	// 启动任务处理器 (阻塞运行)
	if err := asynqServer.Run(global.GVA_ASYNQ_MUX); err != nil {
		global.GVA_LOG.Error("[Asynq] 任务服务启动失败", zap.Error(err))
	}
}

// ============================================================================
// 系统任务定义
// ============================================================================

// 任务类型常量
const (
	TypeClearTable = "system:clear_table" // 清理表任务
)

// HandleClearTableTask 处理清理表任务
func HandleClearTableTask(ctx context.Context, t *asynq.Task) error {
	var clearTableDetail []common.ClearDB

	clearTableDetail = append(clearTableDetail, common.ClearDB{
		TableName:    "sys_operation_records",
		CompareField: "created_at",
		Interval:     "2160h", // 90天
	})

	clearTableDetail = append(clearTableDetail, common.ClearDB{
		TableName:    "jwt_blacklists",
		CompareField: "created_at",
		Interval:     "168h", // 7天
	})

	if global.GVA_DB == nil {
		return errors.New("数据库连接为空")
	}

	totalDeleted := 0
	for _, detail := range clearTableDetail {
		duration, err := time.ParseDuration(detail.Interval)
		if err != nil {
			return fmt.Errorf("解析时间间隔失败: %v", err)
		}

		if duration < 0 {
			return errors.New("时间间隔不能为负数")
		}

		cutoffTime := time.Now().Add(-duration)
		result := global.GVA_DB.Exec(
			fmt.Sprintf("DELETE FROM %s WHERE %s < ?", detail.TableName, detail.CompareField),
			cutoffTime,
		)

		if result.Error != nil {
			global.GVA_LOG.Error("[清理表任务] 清理失败",
				zap.String("table", detail.TableName),
				zap.Error(result.Error))
			return fmt.Errorf("清理表 %s 失败: %v", detail.TableName, result.Error)
		}

		totalDeleted += int(result.RowsAffected)
	}

	global.GVA_LOG.Info("[清理表任务] 执行完成", zap.Int("deleted", totalDeleted))
	return nil
}
