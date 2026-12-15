package service

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

// staleSweepInterval 僵尸任务巡检周期。
const staleSweepInterval = 5 * time.Minute

// StartStaleSweeper 后台定时把僵尸"生成中"任务收口为失败。
// 取代原来塞在每次列表 GET 里的写库（读接口不应有副作用）。进程级单协程，自带 recover，
// panic 只跳过本轮、不终止巡检。
func StartStaleSweeper() {
	go func() {
		ticker := time.NewTicker(staleSweepInterval)
		defer ticker.Stop()
		for range ticker.C {
			func() {
				defer func() {
					if r := recover(); r != nil {
						global.GVA_LOG.Error("stale sweeper panic", zap.Any("recover", r))
					}
				}()
				ServiceGroupApp.AiImageService.sweepStaleAiImages()
				ServiceGroupApp.AiVideoService.sweepStaleAiVideos()
			}()
		}
	}()
}
