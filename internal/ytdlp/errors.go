package ytdlp

import (
	"errors"
	"fmt"
)

// Sentinel errors: dicek pemanggil dengan errors.Is.
var (
	ErrNotInstalled = errors.New("program tidak ditemukan di PATH")
	ErrCanceled     = errors.New("operasi dibatalkan")
	ErrTimeout      = errors.New("yt-dlp timeout")
)

// CommandError membawa detail kegagalan proses yt-dlp.
// Dicek pemanggil dengan errors.As.
type CommandError struct {
	Err    error
	Stderr string
}

func (e *CommandError) Error() string {
	if e.Stderr == "" {
		return fmt.Sprintf("yt-dlp gagal: %v", e.Err)
	}
	return fmt.Sprintf("yt-dlp gagal: %v: %s", e.Err, e.Stderr)
}

func (e *CommandError) Unwrap() error { return e.Err }
