package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// collectURLs menggabungkan URL dari -url, argumen di akhir perintah, dan file -file.
func collectURLs(single, file string, args []string) ([]string, error) {
	var urls []string
	if single != "" {
		urls = append(urls, single)
	}
	urls = append(urls, args...)

	if file != "" {
		f, err := os.Open(file)
		if err != nil {
			return nil, fmt.Errorf("gagal membuka -file: %w", err)
		}
		defer f.Close()

		fromFile, err := readURLList(f)
		if err != nil {
			return nil, fmt.Errorf("gagal membaca -file: %w", err)
		}
		urls = append(urls, fromFile...)
	}
	return dedupe(urls), nil
}

// readURLList membaca satu URL per baris; baris kosong dan yang diawali # diabaikan.
func readURLList(r io.Reader) ([]string, error) {
	var urls []string
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		// Notepad di Windows kadang menambah BOM di awal file.
		line := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}
	return urls, sc.Err()
}

// dedupe membuang URL kembar, urutan asli dipertahankan.
func dedupe(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, u := range in {
		if _, ok := seen[u]; ok {
			continue
		}
		seen[u] = struct{}{}
		out = append(out, u)
	}
	return out
}
