package ytdlp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

type Format struct {
	FormatID       string `json:"format_id"`
	Ext            string `json:"ext"`
	Resolution     string `json:"resolution"`
	Height         int    `json:"height"`
	VCodec         string `json:"vcodec"`
	ACodec         string `json:"acodec"`
	FileSize       int64  `json:"filesize"`
	FileSizeApprox int64  `json:"filesize_approx"`
}

func (f Format) HasVideo() bool { return f.VCodec != "" && f.VCodec != "none" }
func (f Format) HasAudio() bool { return f.ACodec != "" && f.ACodec != "none" }

func (f Format) Size() int64 {
	if f.FileSize > 0 {
		return f.FileSize
	}
	return f.FileSizeApprox
}

type VideoInfo struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Uploader string   `json:"uploader"`
	Duration float64  `json:"duration"`
	Formats  []Format `json:"formats"`
}

func (v VideoInfo) DurationString() string {
	total := int(v.Duration)
	h, m, s := total/3600, (total%3600)/60, total%60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

// FetchInfo menjalankan yt-dlp dan mengembalikan metadata video.
func (c *Client) FetchInfo(ctx context.Context, videoURL string) (*VideoInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, c.InfoTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, c.Bin,
		"--dump-single-json", "--no-playlist", "--no-warnings", videoURL)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			return nil, ErrTimeout
		case errors.Is(ctx.Err(), context.Canceled):
			return nil, ErrCanceled
		}
		return nil, &CommandError{Err: err, Stderr: strings.TrimSpace(stderr.String())}
	}
	return parseInfo(stdout.Bytes())
}

// parseInfo dipisah supaya bisa dites tanpa menjalankan yt-dlp.
func parseInfo(data []byte) (*VideoInfo, error) {
	var info VideoInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("gagal parse JSON: %w", err)
	}
	return &info, nil
}
