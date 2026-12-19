package ytdlp

import (
	"slices"
	"strings"
	"testing"
)

func TestVideoSelector(t *testing.T) {
	if got := videoSelector(0); got != "bv*[ext=mp4]+ba[ext=m4a]/bv*+ba/b" {
		t.Errorf("videoSelector(0) = %q", got)
	}
	if got := videoSelector(720); !strings.Contains(got, "[height<=720]") {
		t.Errorf("videoSelector(720) = %q, harusnya memuat [height<=720]", got)
	}
}

func TestBuildArgs(t *testing.T) {
	const url = "https://youtu.be/x"

	t.Run("audio saja", func(t *testing.T) {
		args := buildArgs(Options{URL: url, OutDir: "out", AudioOnly: true})
		if !slices.Contains(args, "-x") || !slices.Contains(args, "mp3") {
			t.Errorf("args audio tidak lengkap: %v", args)
		}
		if slices.Contains(args, "-f") {
			t.Errorf("mode audio tidak boleh memakai -f: %v", args)
		}
		if args[len(args)-1] != url {
			t.Errorf("argumen terakhir harus URL, dapat %q", args[len(args)-1])
		}
	})

	t.Run("video dengan batas tinggi", func(t *testing.T) {
		args := buildArgs(Options{URL: url, OutDir: "out", Height: 720})
		i := slices.Index(args, "-f")
		if i == -1 || i+1 >= len(args) {
			t.Fatalf("flag -f tidak ditemukan: %v", args)
		}
		if !strings.Contains(args[i+1], "height<=720") {
			t.Errorf("selector = %q", args[i+1])
		}
		if slices.Contains(args, "-x") {
			t.Errorf("mode video tidak boleh memakai -x: %v", args)
		}
		if args[len(args)-1] != url {
			t.Errorf("argumen terakhir harus URL, dapat %q", args[len(args)-1])
		}
	})
}

func TestParseProgress(t *testing.T) {
	tests := []struct {
		name   string
		line   string
		want   Progress
		wantOK bool
	}{
		{"progress normal", "PROGRESS| 45.2%|1.5MiB/s|00:10",
			Progress{Percent: "45.2%", Speed: "1.5MiB/s", ETA: "00:10"}, true},
		{"merge", `[Merger] Merging formats into "x.mp4"`,
			Progress{Note: "Menggabungkan video + audio..."}, true},
		{"ekstrak audio", "[ExtractAudio] Destination: x.mp3",
			Progress{Note: "Mengonversi ke MP3..."}, true},
		{"baris lain diabaikan", "[youtube] Extracting URL", Progress{}, false},
		{"progress rusak", "PROGRESS|45%|1MiB/s", Progress{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseProgress(tt.line)
			if ok != tt.wantOK || got != tt.want {
				t.Errorf("parseProgress(%q) = (%+v, %v), want (%+v, %v)",
					tt.line, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
