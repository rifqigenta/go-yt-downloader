package youtube

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

var ErrNotYouTubeURL = errors.New("bukan URL YouTube")

// ValidateURL memastikan URL berskema http/https dan berhost YouTube.
func ValidateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("URL tidak valid: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("%w: skema harus http/https", ErrNotYouTubeURL)
	}

	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	switch host {
	case "youtube.com", "m.youtube.com", "music.youtube.com", "youtu.be":
		return nil
	}
	return fmt.Errorf("%w: %s", ErrNotYouTubeURL, u.Hostname())
}
