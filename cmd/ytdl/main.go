package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"ytdl-go/internal/batch"
	"ytdl-go/internal/youtube"
	"ytdl-go/internal/ytdlp"
)

type backend interface {
	FetchInfo(ctx context.Context, videoURL string) (*ytdlp.VideoInfo, error)
	Download(ctx context.Context, opts ytdlp.Options, onProgress func(ytdlp.Progress)) error
}

// Pengecekan saat compile.
var _ backend = (*ytdlp.Client)(nil)

type config struct {
	opts    ytdlp.Options // URL diisi per job oleh batch
	urls    []string
	workers int
	list    bool
}

func main() {
	os.Exit(realMain())
}

func realMain() int {
	cfg, err := parseFlags()
	if err != nil {
		report(err)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	client := ytdlp.NewClient()
	if err := client.Check(); err != nil {
		report(err)
		return 1
	}
	if err := run(ctx, os.Stdout, client, cfg); err != nil {
		report(err)
		return 1
	}
	return 0
}

func parseFlags() (config, error) {
	var cfg config
	var single, file string

	flag.StringVar(&single, "url", "", "satu URL video YouTube")
	flag.StringVar(&file, "file", "", "file teks berisi daftar URL (satu per baris)")
	flag.IntVar(&cfg.opts.Height, "q", 0, "tinggi maksimum video, mis. 720 (0 = terbaik)")
	flag.BoolVar(&cfg.opts.AudioOnly, "audio", false, "unduh audio saja (MP3)")
	flag.StringVar(&cfg.opts.OutDir, "out", "downloads", "folder output")
	flag.IntVar(&cfg.workers, "j", 2, "jumlah download paralel")
	flag.BoolVar(&cfg.list, "list", false, "hanya tampilkan daftar format (satu URL)")
	flag.Parse()

	urls, err := collectURLs(single, file, flag.Args())
	if err != nil {
		return cfg, err
	}
	cfg.urls = urls
	return cfg, nil
}

func run(ctx context.Context, out io.Writer, b backend, cfg config) error {
	if len(cfg.urls) == 0 {
		return errors.New("belum ada URL: pakai -url, -file, atau tulis URL di akhir perintah")
	}
	for _, u := range cfg.urls {
		if err := youtube.ValidateURL(u); err != nil {
			return fmt.Errorf("%s: %w", u, err)
		}
	}

	if cfg.list {
		return listFormats(ctx, out, b, cfg.urls)
	}
	return downloadAll(ctx, out, b, cfg)
}

func listFormats(ctx context.Context, out io.Writer, b backend, urls []string) error {
	if len(urls) != 1 {
		return errors.New("-list hanya untuk satu URL")
	}
	fmt.Fprintln(out, "Mengambil info video...")
	info, err := b.FetchInfo(ctx, urls[0])
	if err != nil {
		return err
	}
	printInfo(out, info)
	return printFormats(out, info)
}

func downloadAll(ctx context.Context, out io.Writer, b backend, cfg config) error {
	total := len(cfg.urls)
	mode := "video"
	if cfg.opts.AudioOnly {
		mode = "audio MP3"
	}
	fmt.Fprintf(out, "Mengunduh %d video (%s), paralel maksimal %d\n\n", total, mode, cfg.workers)

	results := batch.Run(ctx, b, cfg.urls, cfg.opts, cfg.workers, printEvent(out, total))

	if ctx.Err() != nil {
		return ytdlp.ErrCanceled
	}

	failed := 0
	for _, r := range results {
		if r.Err != nil {
			failed++
		}
	}

	absDir, _ := filepath.Abs(cfg.opts.OutDir)
	fmt.Fprintf(out, "\nRingkasan: %d berhasil, %d gagal. Folder: %s\n", total-failed, failed, absDir)

	if failed == 0 {
		return nil
	}
	for _, r := range results {
		if r.Err != nil {
			fmt.Fprintf(out, "  - %s\n    %v\n", resultLabel(r), r.Err)
		}
	}
	return fmt.Errorf("%d dari %d download gagal", failed, total)
}

func report(err error) {
	if errors.Is(err, ytdlp.ErrCanceled) {
		fmt.Fprintln(os.Stderr, "Dibatalkan.")
		return
	}
	fmt.Fprintln(os.Stderr, "error:", err)

	var cmdErr *ytdlp.CommandError
	if errors.As(err, &cmdErr) && strings.Contains(cmdErr.Stderr, "Sign in") {
		fmt.Fprintln(os.Stderr, "hint: coba update dulu dengan `yt-dlp -U`")
	}
}
