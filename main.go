package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"text/tabwriter"
)

func main() {
	rawURL := flag.String("url", "", "URL video YouTube")
	quality := flag.Int("q", 0, "tinggi maksimum video, mis. 720 (0 = terbaik)")
	audio := flag.Bool("audio", false, "unduh audio saja (MP3)")
	outDir := flag.String("out", "downloads", "folder output")
	list := flag.Bool("list", false, "hanya tampilkan daftar format")
	flag.Parse()

	// Ctrl+C membatalkan context, dan yt-dlp ikut dimatikan.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)

	opts := DownloadOptions{
		URL:       *rawURL,
		OutDir:    *outDir,
		Height:    *quality,
		AudioOnly: *audio,
	}

	if err := run(ctx, opts, *list); err != nil {
		stop()
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	stop()
}

func run(ctx context.Context, opts DownloadOptions, listOnly bool) error {
	if opts.URL == "" {
		return errors.New("flag -url wajib diisi")
	}
	if err := validateYouTubeURL(opts.URL); err != nil {
		return err
	}
	for _, tool := range []string{"yt-dlp", "ffmpeg"} {
		if _, err := exec.LookPath(tool); err != nil {
			return fmt.Errorf("%s tidak ditemukan di PATH: %w", tool, err)
		}
	}

	fmt.Println("Mengambil info video...")
	info, err := FetchInfo(ctx, opts.URL)
	if err != nil {
		return err
	}

	fmt.Printf("Judul   : %s\n", info.Title)
	fmt.Printf("Channel : %s\n", info.Uploader)
	fmt.Printf("Durasi  : %s\n\n", info.DurationString())

	if listOnly {
		return printFormats(info)
	}

	mode := "video"
	if opts.AudioOnly {
		mode = "audio MP3"
	}
	fmt.Printf("Mulai download (%s)...\n", mode)

	if err := Download(ctx, opts, printProgress); err != nil {
		fmt.Println()
		return err
	}

	absDir, _ := filepath.Abs(opts.OutDir)
	fmt.Printf("\nSelesai! File ada di folder: %s\n", absDir)
	return nil
}

func printProgress(p Progress) {
	if p.Note != "" {
		fmt.Printf("\r%-70s\n", p.Note)
		return
	}
	fmt.Printf("\r%-70s", fmt.Sprintf("%s  |  %s  |  ETA %s", p.Percent, p.Speed, p.ETA))
}

func printFormats(info *VideoInfo) error {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tEXT\tRESOLUSI\tTIPE\tUKURAN")
	for _, f := range info.Formats {
		if !f.HasVideo() && !f.HasAudio() {
			continue
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
			f.FormatID, f.Ext, f.Resolution, formatType(f), formatBytes(f.Size()))
	}
	return w.Flush()
}

func formatType(f Format) string {
	switch {
	case f.HasVideo() && f.HasAudio():
		return "video+audio"
	case f.HasVideo():
		return "video saja"
	default:
		return "audio saja"
	}
}

func formatBytes(n int64) string {
	if n <= 0 {
		return "-"
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGT"[exp])
}

func validateYouTubeURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("URL tidak valid: %w", err)
	}

	host := strings.TrimPrefix(u.Hostname(), "www.")
	switch host {
	case "youtube.com", "m.youtube.com", "youtu.be":
		return nil
	}
	return fmt.Errorf("bukan URL YouTube: %s", u.Hostname())
}
