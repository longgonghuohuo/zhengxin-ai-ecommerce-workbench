package service

import (
	"testing"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
)

func TestComputeNextRun_Daily(t *testing.T) {
	task := &model.AgentScheduledTask{ScheduleType: "daily", Hour: 9, Minute: 30}
	// 当天 08:00 → 当天 09:30
	after := time.Date(2026, 7, 21, 8, 0, 0, 0, time.Local)
	got := computeNextRun(task, after)
	want := time.Date(2026, 7, 21, 9, 30, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Fatalf("daily 未到点: got=%v want=%v", got, want)
	}
	// 当天 10:00 → 次日 09:30
	after = time.Date(2026, 7, 21, 10, 0, 0, 0, time.Local)
	got = computeNextRun(task, after)
	want = time.Date(2026, 7, 22, 9, 30, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Fatalf("daily 已过点: got=%v want=%v", got, want)
	}
	// 正好等于运行时刻 → 推到明天(不重复今天)
	after = want
	got = computeNextRun(task, after)
	if !got.Equal(want.AddDate(0, 0, 1)) {
		t.Fatalf("daily 等于点: got=%v", got)
	}
}

func TestComputeNextRun_Weekly(t *testing.T) {
	// 每周一 09:00；2026-07-21 是周二
	task := &model.AgentScheduledTask{ScheduleType: "weekly", Hour: 9, Minute: 0, Weekday: 1}
	after := time.Date(2026, 7, 21, 8, 0, 0, 0, time.Local) // 周二
	got := computeNextRun(task, after)
	want := time.Date(2026, 7, 27, 9, 0, 0, 0, time.Local) // 下周一
	if !got.Equal(want) {
		t.Fatalf("weekly 跨周: got=%v want=%v", got, want)
	}
	// 当天就是目标 weekday 且未到点 → 当天
	task2 := &model.AgentScheduledTask{ScheduleType: "weekly", Hour: 23, Minute: 0, Weekday: 2} // 周二
	got = computeNextRun(task2, after)
	want = time.Date(2026, 7, 21, 23, 0, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Fatalf("weekly 当天未到点: got=%v want=%v", got, want)
	}
	// 当天是目标 weekday 但已过点 → 下周同日
	after = time.Date(2026, 7, 21, 23, 30, 0, 0, time.Local)
	got = computeNextRun(task2, after)
	want = time.Date(2026, 7, 28, 23, 0, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Fatalf("weekly 当天已过点: got=%v want=%v", got, want)
	}
}
