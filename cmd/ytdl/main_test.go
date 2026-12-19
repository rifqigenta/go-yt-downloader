package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"ytdl-go/internal/ytdlp"
)

// fakeBackend dipanggil dari banyak goroutine, jadi field-nya dilindungi mutex.
type fakeBackend struct {
	info    *ytdlp.VideoInfo
	infoErr error
	failURL string

	mu         sync.Mutex
	downloaded []string
	gotOpts    ytdlp.Options
}

func (f *fakeBackend) FetchInfo(ctx context.Context, videoURL string) (*ytdlp.VideoInfo, error) {
	return f.info, f.infoErr
}

func (f *fakeBackend) Download(ctx context.Context, opts ytdlp.Options, onProgress func(ytdlp.Progress)) error {
	f.mu.Lock()
	f.downloaded = append(f.downloaded, opts.URL)
	f.gotOpts = opts
	f.mu.Unlock()

	onProgress(ytdlp.Progress{Percent: "50%", Speed: "1MiB/s", ETA: "00:01"})
	if opts.URL == f.failURL {
		return errors.New("boom")
	}
	return nil
}

func newFake() *fakeBackend {
	return &fakeBackend{info: &ytdlp.VideoInfo{
		Title:    "Judul Tes",
		Uploader: "Channel Tes",
		Duration: 65,
		Formats: []ytdlp.Format{
			{FormatID: "18", Ext: "mp4", Resolution: "640x360", VCodec: "avc1", ACodec: "mp4a"},
		},
	}}
}

const (
	url1 = "https://www.youtube.com/watch?v=abc"
	url2 = "https://youtu.be/xyz"
)

func TestRun_TanpaURL(t *testing.T) {
	fake := newFake()
	if err := run(context.Background(), &bytes.Buffer{}, fake, config{}); err == nil {
		t.Fatal("harusnya error saat tidak ada URL")
	}
	if len(fake.downloaded) != 0 {
		t.Error("tidak boleh mulai download")
	}
}

func TestRun_URLBukanYouTube(t *testing.T) {
	cfg := config{urls: []string{url1, "https://google.com"}, workers: 2}
	if err := run(context.Background(), &bytes.Buffer{}, newFake(), cfg); err == nil {
		t.Fatal("harusnya error untuk URL non-YouTube")
	}
}

func TestRun_ListSaja(t *testing.T) {
	fake := newFake()
	var out bytes.Buffer

	if err := run(context.Background(), &out, fake, config{urls: []string{url1}, list: true}); err != nil {
		t.Fatalf("run error: %v", err)
	}
	if len(fake.downloaded) != 0 {
		t.Error("mode -list tidak boleh download")
	}
	if !strings.Contains(out.String(), "Judul Tes") || !strings.Contains(out.String(), "video+audio") {
		t.Errorf("output tidak sesuai:\n%s", out.String())
	}
}

func TestRun_ListButuhSatuURL(t *testing.T) {
	cfg := config{urls: []string{url1, url2}, list: true}
	if err := run(context.Background(), &bytes.Buffer{}, newFake(), cfg); err == nil {
		t.Fatal("harusnya error: -list dengan dua URL")
	}
}

func TestRun_DownloadBanyak(t *testing.T) {
	fake := newFake()
	var out bytes.Buffer
	cfg := config{
		urls:    []string{url1, url2},
		workers: 2,
		opts:    ytdlp.Options{OutDir: "hasil", Height: 720},
	}

	if err := run(context.Background(), &out, fake, cfg); err != nil {
		t.Fatalf("run error: %v", err)
	}
	if len(fake.downloaded) != 2 {
		t.Fatalf("downloaded = %v, want 2 URL", fake.downloaded)
	}
	if fake.gotOpts.Height != 720 {
		t.Errorf("Height = %d, want 720", fake.gotOpts.Height)
	}
	if !strings.Contains(out.String(), "2 berhasil, 0 gagal") {
		t.Errorf("ringkasan tidak sesuai:\n%s", out.String())
	}
}

func TestRun_SebagianGagal(t *testing.T) {
	fake := newFake()
	fake.failURL = url2
	var out bytes.Buffer
	cfg := config{urls: []string{url1, url2}, workers: 2}

	err := run(context.Background(), &out, fake, cfg)
	if err == nil {
		t.Fatal("harusnya error karena ada yang gagal")
	}
	if len(fake.downloaded) != 2 {
		t.Errorf("kedua URL harusnya dicoba, downloaded = %v", fake.downloaded)
	}
	if !strings.Contains(out.String(), "1 berhasil, 1 gagal") {
		t.Errorf("ringkasan tidak sesuai:\n%s", out.String())
	}
}

func TestRun_Dibatalkan(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	cfg := config{urls: []string{url1, url2}, workers: 2}
	err := run(ctx, &bytes.Buffer{}, newFake(), cfg)
	if !errors.Is(err, ytdlp.ErrCanceled) {
		t.Fatalf("err = %v, want ErrCanceled", err)
	}
}
