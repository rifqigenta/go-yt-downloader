package ytdlp

import "testing"

const sampleJSON = `{
  "id": "abc",
  "title": "Judul Tes",
  "uploader": "Channel Tes",
  "duration": 3725.0,
  "formats": [
    {"format_id": "18", "ext": "mp4", "resolution": "640x360", "height": 360,
     "vcodec": "avc1", "acodec": "mp4a", "filesize": 1000},
    {"format_id": "140", "ext": "m4a", "resolution": "audio only",
     "vcodec": "none", "acodec": "mp4a", "filesize_approx": 500}
  ]
}`

func TestParseInfo(t *testing.T) {
	info, err := parseInfo([]byte(sampleJSON))
	if err != nil {
		t.Fatalf("parseInfo error: %v", err)
	}
	if info.Title != "Judul Tes" {
		t.Errorf("Title = %q", info.Title)
	}
	if got := info.DurationString(); got != "01:02:05" {
		t.Errorf("DurationString = %q, want 01:02:05", got)
	}
	if len(info.Formats) != 2 {
		t.Fatalf("len(Formats) = %d, want 2", len(info.Formats))
	}

	video, audio := info.Formats[0], info.Formats[1]
	if !video.HasVideo() || !video.HasAudio() {
		t.Errorf("format 18 harusnya video+audio")
	}
	if audio.HasVideo() || !audio.HasAudio() {
		t.Errorf("format 140 harusnya audio saja")
	}
	if audio.Size() != 500 {
		t.Errorf("audio.Size() = %d, want 500 (dari filesize_approx)", audio.Size())
	}
}

func TestParseInfo_InvalidJSON(t *testing.T) {
	if _, err := parseInfo([]byte("bukan json")); err == nil {
		t.Fatal("harusnya error untuk JSON rusak")
	}
}
