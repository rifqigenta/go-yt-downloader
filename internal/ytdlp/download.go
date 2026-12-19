package ytdlp

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Options struct {
	URL       string
	OutDir    string
	Height    int  // tinggi maksimum video, 0 = terbaik
	AudioOnly bool // true = ekstrak audio jadi MP3
}

type Progress struct {
	Percent string
	Speed   string
	ETA     string
	Note    string // status non-download (merge/konversi)
}

func videoSelector(height int) string {
	if height <= 0 {
		return "bv*[ext=mp4]+ba[ext=m4a]/bv*+ba/b"
	}
	h := fmt.Sprintf("[height<=%d]", height)
	return fmt.Sprintf("bv*[ext=mp4]%s+ba[ext=m4a]/bv*%s+ba/b%s", h, h, h)
}

func buildArgs(opts Options) []string {
	args := []string{
		"--no-playlist",
		"--no-warnings",
		"--newline",
		"--windows-filenames",
		"--progress-template",
		"download:PROGRESS|%(progress._percent_str)s|%(progress._speed_str)s|%(progress._eta_str)s",
		"-o", filepath.Join(opts.OutDir, "%(title)s [%(id)s].%(ext)s"),
	}

	if opts.AudioOnly {
		args = append(args, "-x", "--audio-format", "mp3", "--audio-quality", "0")
	} else {
		args = append(args, "-f", videoSelector(opts.Height), "--merge-output-format", "mp4")
	}
	return append(args, opts.URL)
}

func parseProgress(line string) (Progress, bool) {
	if strings.HasPrefix(line, "PROGRESS|") {
		parts := strings.Split(line, "|")
		if len(parts) != 4 {
			return Progress{}, false
		}
		return Progress{
			Percent: strings.TrimSpace(parts[1]),
			Speed:   strings.TrimSpace(parts[2]),
			ETA:     strings.TrimSpace(parts[3]),
		}, true
	}

	switch {
	case strings.HasPrefix(line, "[Merger]"):
		return Progress{Note: "Menggabungkan video + audio..."}, true
	case strings.HasPrefix(line, "[ExtractAudio]"):
		return Progress{Note: "Mengonversi ke MP3..."}, true
	}
	return Progress{}, false
}

// Download menjalankan yt-dlp dan melaporkan progress lewat callback.
func (c *Client) Download(ctx context.Context, opts Options, onProgress func(Progress)) error {
	if err := os.MkdirAll(opts.OutDir, 0o755); err != nil {
		return fmt.Errorf("gagal membuat folder output: %w", err)
	}

	cmd := exec.CommandContext(ctx, c.Bin, buildArgs(opts)...)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("gagal membuka stdout: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("gagal menjalankan yt-dlp: %w", err)
	}

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		if p, ok := parseProgress(scanner.Text()); ok {
			onProgress(p)
		}
	}

	if err := cmd.Wait(); err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return ErrCanceled
		}
		return &CommandError{Err: err, Stderr: strings.TrimSpace(stderr.String())}
	}
	return nil
}
