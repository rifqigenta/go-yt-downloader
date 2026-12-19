package ytdlp

import (
	"fmt"
	"os/exec"
	"time"
)

// Client membungkus pemanggilan yt-dlp.
type Client struct {
	Bin         string        // nama/path binary yt-dlp
	InfoTimeout time.Duration // batas waktu ambil metadata
}

func NewClient() *Client {
	return &Client{Bin: "yt-dlp", InfoTimeout: 60 * time.Second}
}

// Check memastikan yt-dlp dan ffmpeg tersedia.
func (c *Client) Check() error {
	for _, tool := range []string{c.Bin, "ffmpeg"} {
		if _, err := exec.LookPath(tool); err != nil {
			return fmt.Errorf("%w: %s", ErrNotInstalled, tool)
		}
	}
	return nil
}
