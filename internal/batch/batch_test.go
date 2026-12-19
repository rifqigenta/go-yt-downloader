package batch

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"ytdl-go/internal/ytdlp"
)

type fakeDL struct {
	delay   time.Duration
	failURL string

	mu        sync.Mutex
	active    int
	maxActive int
}

func (f *fakeDL) FetchInfo(ctx context.Context, u string) (*ytdlp.VideoInfo, error) {
	return &ytdlp.VideoInfo{Title: "Judul " + u}, nil
}

func (f *fakeDL) Download(ctx context.Context, opts ytdlp.Options, onProgress func(ytdlp.Progress)) error {
	f.mu.Lock()
	f.active++
	if f.active > f.maxActive {
		f.maxActive = f.active
	}
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		f.active--
		f.mu.Unlock()
	}()

	onProgress(ytdlp.Progress{Percent: "50%"})

	select {
	case <-time.After(f.delay):
	case <-ctx.Done():
		return ytdlp.ErrCanceled
	}
	if opts.URL == f.failURL {
		return errors.New("boom")
	}
	return nil
}

func TestRun_BatasParalel(t *testing.T) {
	fake := &fakeDL{delay: 50 * time.Millisecond}
	urls := []string{"a", "b", "c", "d", "e", "f"}

	results := Run(context.Background(), fake, urls, ytdlp.Options{}, 2, func(Event) {})

	for _, r := range results {
		if r.Err != nil {
			t.Errorf("%s: err = %v", r.URL, r.Err)
		}
	}
	if fake.maxActive != 2 {
		t.Errorf("maxActive = %d, want 2", fake.maxActive)
	}
}

func TestRun_SatuGagalYangLainJalan(t *testing.T) {
	fake := &fakeDL{failURL: "b"}
	results := Run(context.Background(), fake, []string{"a", "b", "c"}, ytdlp.Options{}, 3, func(Event) {})

	if results[0].Err != nil || results[2].Err != nil {
		t.Errorf("a dan c harusnya sukses: %v, %v", results[0].Err, results[2].Err)
	}
	if results[1].Err == nil {
		t.Error("b harusnya gagal")
	}
}

func TestRun_Dibatalkan(t *testing.T) {
	fake := &fakeDL{delay: time.Second}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // batal sebelum mulai

	results := Run(ctx, fake, []string{"a", "b", "c"}, ytdlp.Options{}, 2, func(Event) {})

	for _, r := range results {
		if !errors.Is(r.Err, ErrSkipped) {
			t.Errorf("%s: err = %v, want ErrSkipped", r.URL, r.Err)
		}
	}
	if fake.maxActive != 0 {
		t.Error("Download tidak boleh dijalankan")
	}
}

func TestRun_EventPerJob(t *testing.T) {
	fake := &fakeDL{}
	var events []Event // aman tanpa mutex: onEvent dipanggil serial

	Run(context.Background(), fake, []string{"a", "b", "c"}, ytdlp.Options{}, 2,
		func(e Event) { events = append(events, e) })

	started, done := map[int]bool{}, map[int]bool{}
	for _, e := range events {
		switch e.Status {
		case StatusStarted:
			started[e.Index] = true
		case StatusDone:
			done[e.Index] = true
		}
	}
	if len(started) != 3 || len(done) != 3 {
		t.Errorf("started=%d done=%d, want 3 dan 3", len(started), len(done))
	}
}
