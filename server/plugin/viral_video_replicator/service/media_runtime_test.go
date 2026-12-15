package service

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInspectMediaRuntimeUsesExplicitExecutables(t *testing.T) {
	ffmpegPath := writeMediaTestExecutable(t, "ffmpeg-test", "#!/bin/sh\nprintf 'ffmpeg version test-7.0\\n'\n")
	ffprobePath := writeMediaTestExecutable(t, "ffprobe-test", "#!/bin/sh\nprintf 'ffprobe version test-7.0\\n'\n")
	t.Setenv(ffmpegPathEnv, ffmpegPath)
	t.Setenv(ffprobePathEnv, ffprobePath)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	runtime, err := inspectMediaRuntime(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.FFmpegPath != ffmpegPath || runtime.FFprobePath != ffprobePath {
		t.Fatalf("unexpected runtime paths: %#v", runtime)
	}
	if runtime.Version != "ffmpeg version test-7.0" {
		t.Fatalf("unexpected version: %q", runtime.Version)
	}
}

func TestInspectMediaRuntimeReportsMissingFFprobe(t *testing.T) {
	ffmpegPath := writeMediaTestExecutable(t, "ffmpeg-test", "#!/bin/sh\nprintf 'ffmpeg version test-7.0\\n'\n")
	t.Setenv(ffmpegPathEnv, ffmpegPath)
	t.Setenv(ffprobePathEnv, filepath.Join(t.TempDir(), "missing-ffprobe"))

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err := inspectMediaRuntime(ctx)
	if err == nil || !strings.Contains(err.Error(), "FFprobe") {
		t.Fatalf("expected an actionable ffprobe error, got %v", err)
	}
}

func TestInspectMediaRuntimeRejectsFFmpegMasqueradingAsFFprobe(t *testing.T) {
	ffmpegPath := writeMediaTestExecutable(t, "ffmpeg-test", "#!/bin/sh\nprintf 'ffmpeg version test-7.0\\n'\n")
	wrongFFprobePath := writeMediaTestExecutable(t, "ffprobe-test", "#!/bin/sh\nprintf 'ffmpeg version test-7.0\\n'\n")
	t.Setenv(ffmpegPathEnv, ffmpegPath)
	t.Setenv(ffprobePathEnv, wrongFFprobePath)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err := inspectMediaRuntime(ctx)
	if err == nil || !strings.Contains(err.Error(), "错误的可执行文件") {
		t.Fatalf("expected a wrong executable error, got %v", err)
	}
}

func writeMediaTestExecutable(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}
