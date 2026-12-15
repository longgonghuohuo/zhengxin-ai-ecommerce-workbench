package service

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	ffmpegPathEnv  = "NUWA_FFMPEG_PATH"
	ffprobePathEnv = "NUWA_FFPROBE_PATH"
)

type mediaRuntime struct {
	FFmpegPath  string
	FFprobePath string
	Version     string
}

func inspectMediaRuntime(ctx context.Context) (mediaRuntime, error) {
	ffmpegPath, err := resolveMediaBinary(ffmpegPathEnv, "ffmpeg")
	if err != nil {
		return mediaRuntime{}, fmt.Errorf("FFmpeg 不可用: %w", err)
	}
	ffprobePath, err := resolveMediaBinary(ffprobePathEnv, "ffprobe")
	if err != nil {
		return mediaRuntime{}, fmt.Errorf("FFprobe 不可用: %w", err)
	}
	version, err := mediaBinaryVersion(ctx, ffmpegPath, "FFmpeg")
	if err != nil {
		return mediaRuntime{}, err
	}
	if _, err := mediaBinaryVersion(ctx, ffprobePath, "FFprobe"); err != nil {
		return mediaRuntime{}, err
	}
	return mediaRuntime{FFmpegPath: ffmpegPath, FFprobePath: ffprobePath, Version: version}, nil
}

func resolveMediaBinary(envName, fallback string) (string, error) {
	override := strings.TrimSpace(os.Getenv(envName))
	if override == "" {
		path, err := exec.LookPath(fallback)
		if err != nil {
			return "", fmt.Errorf("找不到 %s，请安装后确认服务进程 PATH 可见", fallback)
		}
		return path, nil
	}
	if !filepath.IsAbs(override) {
		return "", fmt.Errorf("%s 必须是绝对路径", envName)
	}
	info, err := os.Stat(override)
	if err != nil {
		return "", fmt.Errorf("%s 指向的文件不存在", envName)
	}
	if info.IsDir() || info.Mode().Perm()&0o111 == 0 {
		return "", fmt.Errorf("%s 指向的文件不可执行", envName)
	}
	return filepath.Clean(override), nil
}

func mediaBinaryVersion(ctx context.Context, path, label string) (string, error) {
	commandCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	output, err := exec.CommandContext(commandCtx, path, "-version").Output()
	if commandCtx.Err() != nil {
		return "", fmt.Errorf("%s 启动检测超时", label)
	}
	if err != nil {
		return "", fmt.Errorf("%s 无法执行", label)
	}
	firstLine, _, _ := strings.Cut(strings.TrimSpace(string(output)), "\n")
	if firstLine == "" {
		return "", fmt.Errorf("%s 未返回版本信息", label)
	}
	wantPrefix := strings.ToLower(label) + " version "
	if !strings.HasPrefix(strings.ToLower(firstLine), wantPrefix) {
		return "", fmt.Errorf("%s 路径指向了错误的可执行文件", label)
	}
	return trimText(firstLine, 160), nil
}
