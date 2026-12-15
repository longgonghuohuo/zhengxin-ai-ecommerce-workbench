package service

import (
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model"
	"go.uber.org/zap"
)

const maxVideoDownloadBytes int64 = 160 << 20

func finalizeVideo(ctx context.Context, task *model.Task) (string, model.QAResult, error) {
	qa := model.QAResult{AudioRequested: task.PreserveAudio}
	mediaTools, err := inspectMediaRuntime(ctx)
	if err != nil {
		return "", qa, fmt.Errorf("服务端音视频运行时不可用: %w", err)
	}
	tempDir, err := os.MkdirTemp("", fmt.Sprintf("viral-video-%d-*", task.ID))
	if err != nil {
		return "", qa, err
	}
	defer func() {
		if cleanupErr := os.RemoveAll(tempDir); cleanupErr != nil {
			global.GVA_LOG.Warn("清理视频复刻临时目录失败", zap.Error(cleanupErr), zap.Uint("taskId", task.ID))
		}
	}()
	generatedPath := filepath.Join(tempDir, "generated.mp4")
	sourcePath := filepath.Join(tempDir, "source.mp4")
	finalPath := filepath.Join(tempDir, "final.mp4")
	if err := downloadVideo(ctx, task.GeneratedVideoURL, generatedPath); err != nil {
		return "", qa, fmt.Errorf("下载生成视频失败: %w", err)
	}
	if task.PreserveAudio {
		if err := downloadVideo(ctx, task.SourceVideoURL, sourcePath); err != nil {
			return "", qa, fmt.Errorf("下载原视频失败: %w", err)
		}
		audioReencoded, err := muxOriginalAudio(ctx, mediaTools.FFmpegPath, generatedPath, sourcePath, finalPath)
		if err != nil {
			return "", qa, err
		}
		qa.AudioPreserved = hasMediaStream(ctx, mediaTools.FFprobePath, finalPath, "a:0")
		if qa.AudioPreserved {
			if audioReencoded {
				qa.FinalizationNote = "原音轨与 MP4 不兼容，已转码为 AAC 后封回生成画面"
			} else {
				qa.FinalizationNote = "已将原视频音轨无重编码封回生成画面"
			}
		} else {
			qa.FinalizationNote = "原视频未检测到可封装音轨，交付视频为无声"
		}
	} else {
		if err := copyFile(generatedPath, finalPath); err != nil {
			return "", qa, err
		}
		qa.FinalizationNote = "用户关闭原声保留，交付模型原始画面"
	}
	qa.VideoStream = hasMediaStream(ctx, mediaTools.FFprobePath, finalPath, "v:0")
	qa.DecodePassed = qa.VideoStream && decodesVideoStream(ctx, mediaTools.FFmpegPath, finalPath)
	if !qa.DecodePassed {
		return "", qa, fmt.Errorf("最终视频解码失败或缺少视频流")
	}
	actualDuration, err := mediaDurationWithProbe(ctx, mediaTools.FFprobePath, finalPath)
	if err != nil {
		return "", qa, fmt.Errorf("读取最终视频时长失败: %w", err)
	}
	targetDuration := float64(task.TargetDuration)
	if targetDuration <= 0 {
		targetDuration = math.Min(15, math.Round(task.SourceDuration))
	}
	qa.DurationSeconds = actualDuration
	qa.DurationDelta = math.Abs(actualDuration - targetDuration)
	if qa.DurationDelta > 0.75 {
		return "", qa, fmt.Errorf("最终视频时长偏差 %.2f 秒超过 0.75 秒阈值", qa.DurationDelta)
	}
	finalURL, err := storeFinalVideo(task, finalPath)
	if err != nil {
		return "", qa, err
	}
	return finalURL, qa, nil
}

func muxOriginalAudio(ctx context.Context, ffmpegPath, generatedPath, sourcePath, finalPath string) (bool, error) {
	commandCtx, cancel := context.WithTimeout(ctx, 8*time.Minute)
	defer cancel()
	baseArgs := []string{"-hide_banner", "-loglevel", "error", "-y",
		"-i", generatedPath, "-i", sourcePath, "-map", "0:v:0", "-map", "1:a:0?",
		"-c:v", "copy"}
	copyArgs := append(append([]string{}, baseArgs...), "-c:a", "copy", "-shortest", "-movflags", "+faststart", finalPath)
	copyOutput, copyErr := exec.CommandContext(commandCtx, ffmpegPath, copyArgs...).CombinedOutput()
	if copyErr == nil {
		return false, nil
	}
	if commandCtx.Err() != nil {
		return false, fmt.Errorf("ffmpeg 原声封装超时: %w", commandCtx.Err())
	}
	transcodeArgs := append(append([]string{}, baseArgs...), "-c:a", "aac", "-b:a", "192k", "-shortest", "-movflags", "+faststart", finalPath)
	transcodeOutput, transcodeErr := exec.CommandContext(commandCtx, ffmpegPath, transcodeArgs...).CombinedOutput()
	if transcodeErr != nil {
		return false, fmt.Errorf("ffmpeg 原声封装失败（直拷与 AAC 回退均失败）: %s", trimText(string(copyOutput)+" "+string(transcodeOutput), 800))
	}
	return true, nil
}

func downloadVideo(ctx context.Context, rawURL, outputPath string) error {
	if err := external_api.ValidateRemoteAssetURL(rawURL); err != nil {
		return err
	}
	client := external_api.NewSafeRemoteHTTPClient(3 * time.Minute)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	file, err := os.OpenFile(outputPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	written, err := io.Copy(file, io.LimitReader(resp.Body, maxVideoDownloadBytes+1))
	if err != nil {
		return err
	}
	if written <= 0 || written > maxVideoDownloadBytes {
		return fmt.Errorf("视频为空或超过 %dMB", maxVideoDownloadBytes>>20)
	}
	return file.Sync()
}

func hasVideoStream(ctx context.Context, path string) bool {
	mediaTools, err := inspectMediaRuntime(ctx)
	return err == nil && hasMediaStream(ctx, mediaTools.FFprobePath, path, "v:0")
}

func hasAudioStream(ctx context.Context, path string) bool {
	mediaTools, err := inspectMediaRuntime(ctx)
	return err == nil && hasMediaStream(ctx, mediaTools.FFprobePath, path, "a:0")
}

func hasMediaStream(ctx context.Context, ffprobePath, path, selector string) bool {
	probeCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	output, err := exec.CommandContext(probeCtx, ffprobePath, "-v", "error", "-select_streams", selector,
		"-show_entries", "stream=index", "-of", "csv=p=0", path).Output()
	return err == nil && strings.TrimSpace(string(output)) != ""
}

func decodesVideoStream(ctx context.Context, ffmpegPath, path string) bool {
	decodeCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	return exec.CommandContext(decodeCtx, ffmpegPath, "-v", "error", "-i", path,
		"-map", "0:v:0", "-f", "null", "-").Run() == nil
}

func mediaDuration(ctx context.Context, path string) (float64, error) {
	mediaTools, err := inspectMediaRuntime(ctx)
	if err != nil {
		return 0, err
	}
	return mediaDurationWithProbe(ctx, mediaTools.FFprobePath, path)
}

func mediaDurationWithProbe(ctx context.Context, ffprobePath, path string) (float64, error) {
	probeCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	output, commandErr := exec.CommandContext(probeCtx, ffprobePath, "-v", "error", "-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1", path).Output()
	if probeCtx.Err() != nil {
		return 0, fmt.Errorf("ffprobe 时长探测超时: %w", probeCtx.Err())
	}
	if commandErr != nil {
		return 0, fmt.Errorf("ffprobe 时长探测失败: %w", commandErr)
	}
	seconds, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
	if err != nil {
		return 0, fmt.Errorf("ffprobe 未返回可解析的时长: %w", err)
	}
	return seconds, nil
}

func storeFinalVideo(task *model.Task, path string) (string, error) {
	if task == nil || task.ID == 0 || task.OrgID == nil || *task.OrgID == 0 {
		return "", fmt.Errorf("视频复刻任务缺少有效企业标识")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	key := fmt.Sprintf("viral-video-replicator/company-%d/task-%d/final-v%d.mp4", *task.OrgID, task.ID, task.QueueVersion)
	qiniu := global.GVA_CONFIG.Qiniu
	if strings.TrimSpace(qiniu.AccessKey) != "" && strings.TrimSpace(qiniu.SecretKey) != "" && strings.TrimSpace(qiniu.Bucket) != "" && strings.TrimSpace(qiniu.ImgPath) != "" {
		url, err := external_api.UploadBytes(content, key)
		if err != nil {
			return "", fmt.Errorf("上传最终视频失败: %w", err)
		}
		return url, nil
	}
	root := strings.TrimSpace(global.GVA_CONFIG.Local.StorePath)
	if root == "" {
		root = "uploads/file"
	}
	fullPath := filepath.Join(root, filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(fullPath, content, 0o644); err != nil {
		return "", err
	}
	base := strings.TrimRight(strings.TrimSpace(global.GVA_CONFIG.Local.Path), "/")
	if base == "" {
		base = "/uploads/file"
	}
	if !strings.HasPrefix(base, "/") && !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		base = "/" + base
	}
	return base + "/" + key, nil
}

func copyFile(source, destination string) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.OpenFile(destination, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer output.Close()
	if _, err := io.Copy(output, input); err != nil {
		return err
	}
	return output.Sync()
}
