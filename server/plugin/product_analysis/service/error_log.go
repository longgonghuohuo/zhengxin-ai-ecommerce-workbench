package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

// ErrorLogEntry 产品分析失败留痕，一行一条 JSON，便于 grep / jq 定位。
type ErrorLogEntry struct {
	Time          string   `json:"time"`
	Endpoint      string   `json:"endpoint"`
	UserID        uint     `json:"userId"`
	Username      string   `json:"username"`
	ClientIP      string   `json:"clientIp"`
	Module        string   `json:"module,omitempty"`
	Model         string   `json:"model"`
	Files         []string `json:"files,omitempty"`
	TotalBytes    int64    `json:"totalBytes,omitempty"`
	Stage         string   `json:"stage"`
	UpstreamState int      `json:"upstreamStatus,omitempty"`
	Error         string   `json:"error"`
	Upstream      string   `json:"upstream,omitempty"`
	DurationMs    int64    `json:"durationMs"`
}

var errorLogMu sync.Mutex

// ErrorLogDir 失败日志目录：<zap.director>/product_analysis/，按天一个文件。
func ErrorLogDir() string {
	base := "log"
	if global.GVA_CONFIG.Zap.Director != "" {
		base = global.GVA_CONFIG.Zap.Director
	}
	return filepath.Join(base, "product_analysis")
}

// WriteErrorLog 写入失败日志；写文件失败时退回 zap，保证至少有一处留痕。
func WriteErrorLog(entry ErrorLogEntry) {
	now := time.Now()
	entry.Time = now.Format(time.RFC3339)
	if entry.Model == "" {
		entry.Model = AnalysisModelName()
	}
	line, err := json.Marshal(entry)
	if err != nil {
		logFallback(entry, err)
		return
	}
	if global.GVA_LOG != nil {
		global.GVA_LOG.Error("产品分析失败",
			zap.String("endpoint", entry.Endpoint),
			zap.String("username", entry.Username),
			zap.String("stage", entry.Stage),
			zap.Int("upstreamStatus", entry.UpstreamState),
			zap.String("error", entry.Error))
	}

	errorLogMu.Lock()
	defer errorLogMu.Unlock()
	dir := ErrorLogDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		logFallback(entry, err)
		return
	}
	file, err := os.OpenFile(filepath.Join(dir, "errors-"+now.Format("2006-01-02")+".jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		logFallback(entry, err)
		return
	}
	_, writeErr := file.Write(append(line, '\n'))
	closeErr := file.Close()
	if writeErr != nil {
		logFallback(entry, writeErr)
	} else if closeErr != nil {
		logFallback(entry, closeErr)
	}
}

func logFallback(entry ErrorLogEntry, err error) {
	if global.GVA_LOG != nil {
		global.GVA_LOG.Error("写产品分析失败日志出错", zap.Error(err), zap.Any("entry", entry))
	}
}

// Snippet 截断长文本，避免上游返回整页 HTML 撑爆日志。
func Snippet(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "…"
}
