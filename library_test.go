package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLibrarySearchAndMedia(t *testing.T) {
	directory := t.TempDir()
	if err := os.Mkdir(filepath.Join(directory, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	var cover bytes.Buffer
	if err := png.Encode(&cover, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	var frames bytes.Buffer
	frame := func(name string, data []byte) {
		frames.WriteString(name)
		binary.Write(&frames, binary.BigEndian, uint32(len(data)))
		frames.Write([]byte{0, 0})
		frames.Write(data)
	}
	frame("TIT2", []byte("\x00Morning Tide"))
	frame("TPE1", []byte("\x00Echo Band"))
	frame("APIC", append([]byte("\x00image/png\x00\x03\x00"), cover.Bytes()...))
	size := frames.Len()
	header := []byte{'I', 'D', '3', 3, 0, 0, 0, 0, byte(size >> 7), byte(size & 127)}
	tagged := append(header, frames.Bytes()...)
	files := map[string][]byte{
		"first.MP3":        tagged,
		"sub/untitled.mp3": []byte("plain audio"),
		"notes.txt":        []byte("ignored file"),
	}
	for name, contents := range files {
		if err := os.WriteFile(filepath.Join(directory, name), contents, 0600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	handler, err := newLibrary(root)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, url  string
		want, omit []string
	}{
		{"all songs", "/", []string{"Morning Tide", "Echo Band", "/cover/1", "untitled", "未知歌手"}, []string{"notes.txt", "/cover/2"}},
		{"partial title", "/?q=TIDE", []string{"Morning Tide"}, []string{"untitled"}},
		{"partial artist", "/?q=echo", []string{"Echo Band"}, []string{"untitled"}},
		{"no results", "/?q=missing", []string{"找不到符合的歌曲"}, []string{"Morning Tide"}},
		{"playlist index", "/?view=playlists", []string{"<h1>播放清單</h1>", "建立清單", "目前沒有播放清單"}, []string{"Morning Tide"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.url, nil))
			if res.Code != http.StatusOK {
				t.Fatalf("HTTP status = %d", res.Code)
			}
			for _, want := range tc.want {
				if !strings.Contains(res.Body.String(), want) {
					t.Errorf("page missing %q", want)
				}
			}
			for _, omit := range tc.omit {
				if strings.Contains(res.Body.String(), omit) {
					t.Errorf("unexpected %q in page", omit)
				}
			}
		})
	}

	request := httptest.NewRequest(http.MethodGet, "/audio/2", nil)
	request.Header.Set("Range", "bytes=0-4")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, request)
	if res.Code != http.StatusPartialContent || res.Header().Get("Content-Type") != "audio/mpeg" || res.Body.String() != "plain" {
		t.Fatalf("audio range response = %d %v %q", res.Code, res.Header(), res.Body.String())
	}
	res = httptest.NewRecorder()
	handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/cover/1", nil))
	if res.Code != http.StatusOK || res.Header().Get("Content-Type") != "image/png" || !bytes.Equal(res.Body.Bytes(), cover.Bytes()) {
		t.Fatalf("unexpected cover response: %d %v", res.Code, res.Header())
	}
	for _, url := range []string{"/audio/3", "/cover/2", "/notes.txt"} {
		res = httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, url, nil))
		if res.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404", url, res.Code)
		}
	}
}
