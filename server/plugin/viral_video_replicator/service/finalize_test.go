package service

import (
	"context"
	"math"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestMediaDurationAndStreamQAUseRealFFmpegOutput(t *testing.T) {
	mediaTools, err := inspectMediaRuntime(context.Background())
	if err != nil {
		t.Skipf("media runtime is unavailable: %v", err)
	}
	output := filepath.Join(t.TempDir(), "qa-source.mp4")
	cmd := exec.Command(mediaTools.FFmpegPath, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "color=c=black:s=320x180:r=24:d=4",
		"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=44100:duration=4",
		"-shortest", "-c:v", "mpeg4", "-pix_fmt", "yuv420p", "-c:a", "aac", output)
	if result, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("create ffmpeg fixture: %v %s", err, string(result))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if !hasVideoStream(ctx, output) || !hasAudioStream(ctx, output) || !decodesVideoStream(ctx, mediaTools.FFmpegPath, output) {
		t.Fatal("real fixture should contain decodable video and audio streams")
	}
	duration, err := mediaDuration(ctx, output)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(duration-4) > 0.1 {
		t.Fatalf("unexpected measured duration %.3f", duration)
	}
}

func TestMuxOriginalAudioFallsBackToAACForIncompatibleMOVAudio(t *testing.T) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	tempDir := t.TempDir()
	generatedPath := filepath.Join(tempDir, "generated.mp4")
	sourcePath := filepath.Join(tempDir, "source.mov")
	finalPath := filepath.Join(tempDir, "final.mp4")

	generated := exec.Command(ffmpegPath, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "color=c=black:s=320x180:r=24:d=2", "-c:v", "mpeg4", generatedPath)
	if output, err := generated.CombinedOutput(); err != nil {
		t.Fatalf("create generated fixture: %v %s", err, string(output))
	}
	source := exec.Command(ffmpegPath, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "color=c=blue:s=320x180:r=24:d=2",
		"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=44100:duration=2",
		"-shortest", "-c:v", "mpeg4", "-c:a", "adpcm_ima_qt", sourcePath)
	if output, err := source.CombinedOutput(); err != nil {
		t.Fatalf("create source fixture: %v %s", err, string(output))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	reencoded, err := muxOriginalAudio(ctx, ffmpegPath, generatedPath, sourcePath, finalPath)
	if err != nil {
		t.Fatal(err)
	}
	if !reencoded {
		t.Fatal("ADPCM audio should require the AAC compatibility fallback")
	}
	if err := exec.Command(ffmpegPath, "-v", "error", "-i", finalPath, "-map", "0:a:0", "-f", "null", "-").Run(); err != nil {
		t.Fatalf("final AAC audio should decode: %v", err)
	}
}
