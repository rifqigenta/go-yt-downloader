package batch

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"ytdl-go/internal/ytdlp"
)

// ErrSkipped: job tidak sempat dijalankan karena dibatalkan.
var ErrSkipped = errors.New("dilewati karena dibatalkan")

// yt-dlp melaporkan progress sangat sering; kita batasi supaya layar tidak banjir.
const progressInterval = 2 * time.Second

// Downloader didefinisikan di sisi pemakai (batch). *ytdlp.Client memenuhinya otomatis.
type Downloader interface {
	FetchInfo(ctx context.Context, videoURL string) (*ytdlp.VideoInfo, error)
	Download(ctx context.Context, opts ytdlp.Options, onProgress func(ytdlp.Progress)) error
}

type Status int

const (
	StatusStarted Status = iota
	StatusProgress
	StatusDone
	StatusFailed
)

// Event = kabar dari satu job.
type Event struct {
	Index    int // urutan URL di daftar input
	URL      string
	Title    string
	Status   Status
	Progress ytdlp.Progress
	Err      error
}

// Result = hasil akhir satu job.
type Result struct {
	URL   string
	Title string
	Err   error
}

type job struct {
	index int
	url   string
}

// Run mengunduh semua URL dengan maksimal `workers` download paralel.
// onEvent dipanggil SERIAL dari satu goroutine, jadi pemanggil tidak perlu mutex.
// Run baru kembali setelah semua job selesai.
func Run(
	ctx context.Context,
	d Downloader,
	urls []string,
	base ytdlp.Options,
	workers int,
	onEvent func(Event),
) []Result {
	if workers < 1 {
		workers = 1
	}
	if workers > len(urls) {
		workers = len(urls)
	}

	// Awalnya semua dianggap "dilewati"; worker menimpa saat job benar-benar diproses.
	results := make([]Result, len(urls))
	for i, u := range urls {
		results[i] = Result{URL: u, Err: ErrSkipped}
	}

	jobs := make(chan job)
	events := make(chan Event, 64)

	// Collector: satu-satunya goroutine yang memanggil onEvent.
	var collector sync.WaitGroup
	collector.Add(1)
	go func() {
		defer collector.Done()
		for e := range events {
			onEvent(e)
		}
	}()

	// Producer: mengisi antrean, berhenti kalau dibatalkan.
	go func() {
		defer close(jobs)
		for i, u := range urls {
			select {
			case jobs <- job{index: i, url: u}:
			case <-ctx.Done():
				return
			}
		}
	}()

	// Workers: tiap worker mengambil job sampai channel ditutup.
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				// Tiap worker menulis ke index berbeda, jadi aman tanpa mutex.
				results[j.index] = process(ctx, d, j, base, events)
			}
		}()
	}

	wg.Wait()     // semua worker selesai
	close(events) // tidak ada lagi pengirim, jadi collector boleh berhenti
	collector.Wait()
	return results
}

func process(ctx context.Context, d Downloader, j job, base ytdlp.Options, events chan<- Event) Result {
	res := Result{URL: j.url}

	emit := func(s Status, p ytdlp.Progress, err error) {
		events <- Event{
			Index: j.index, URL: j.url, Title: res.Title,
			Status: s, Progress: p, Err: err,
		}
	}

	if ctx.Err() != nil {
		res.Err = ErrSkipped
		return res
	}

	info, err := d.FetchInfo(ctx, j.url)
	if err != nil {
		res.Err = err
		emit(StatusFailed, ytdlp.Progress{}, err)
		return res
	}
	res.Title = info.Title
	emit(StatusStarted, ytdlp.Progress{}, nil)

	opts := base // struct disalin, jadi aman diubah per job
	opts.URL = j.url

	var last time.Time
	err = d.Download(ctx, opts, func(p ytdlp.Progress) {
		if p.Note == "" && !strings.HasPrefix(p.Percent, "100") && time.Since(last) < progressInterval {
			return
		}
		last = time.Now()
		emit(StatusProgress, p, nil)
	})
	if err != nil {
		res.Err = err
		emit(StatusFailed, ytdlp.Progress{}, err)
		return res
	}

	emit(StatusDone, ytdlp.Progress{}, nil)
	return res
}
