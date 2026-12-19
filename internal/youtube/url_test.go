package youtube

import "testing"

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"watch url", "https://www.youtube.com/watch?v=dQw4w9WgXcQ", false},
		{"short url", "https://youtu.be/dQw4w9WgXcQ", false},
		{"mobile", "https://m.youtube.com/watch?v=abc", false},
		{"domain lain", "https://google.com", true},
		{"tanpa skema", "youtube.com/watch?v=abc", true},
		{"kosong", "", true},
		{"domain mirip palsu", "https://youtube.com.evil.io/watch", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateURL(tt.url)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateURL(%q) err = %v, wantErr = %v", tt.url, err, tt.wantErr)
			}
		})
	}
}
