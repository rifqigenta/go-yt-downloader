package main

import (
	"fmt"
	"io"
	"text/tabwriter"

	"ytdl-go/internal/batch"
	"ytdl-go/internal/ytdlp"
)

// printEvent membuat callback yang mencetak event batch sebagai baris berlabel [n/total].
func printEvent(out io.Writer, total int) func(batch.Event) {
	return func(e batch.Event) {
		tag := fmt.Sprintf("[%d/%d]", e.Index+1, total)
		name := e.Title
		if name == "" {
			name = e.URL
		}

		switch e.Status {
		case batch.StatusStarted:
			fmt.Fprintf(out, "%s Mulai   : %s\n", tag, name)
		case batch.StatusProgress:
			p := e.Progress
			if p.Note != "" {
				fmt.Fprintf(out, "%s %s\n", tag, p.Note)
				return
			}
			fmt.Fprintf(out, "%s %s | %s | ETA %s\n", tag, p.Percent, p.Speed, p.ETA)
		case batch.StatusDone:
			fmt.Fprintf(out, "%s Selesai : %s\n", tag, name)
		case batch.StatusFailed:
			fmt.Fprintf(out, "%s Gagal   : %s\n", tag, name)
		}
	}
}

func resultLabel(r batch.Result) string {
	if r.Title != "" {
		return r.Title
	}
	return r.URL
}

func printInfo(out io.Writer, info *ytdlp.VideoInfo) {
	fmt.Fprintf(out, "Judul   : %s\n", info.Title)
	fmt.Fprintf(out, "Channel : %s\n", info.Uploader)
	fmt.Fprintf(out, "Durasi  : %s\n\n", info.DurationString())
}

func printFormats(out io.Writer, info *ytdlp.VideoInfo) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tEXT\tRESOLUSI\tTIPE\tUKURAN")
	for _, f := range info.Formats {
		if !f.HasVideo() && !f.HasAudio() {
			continue // lewati storyboard/thumbnail
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
			f.FormatID, f.Ext, f.Resolution, formatType(f), formatBytes(f.Size()))
	}
	return w.Flush()
}

func formatType(f ytdlp.Format) string {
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
