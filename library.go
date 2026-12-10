package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/dhowden/tag"
)

//go:embed library.html
var libraryHTML string

var libraryPage = template.Must(template.New("library").Parse(libraryHTML))

type song struct {
	ID       int
	Key      string
	Title    string
	Artist   string
	HasCover bool
	file     string
}

func runLibrary(directory, address string) error {
	root, err := os.OpenRoot(directory)
	if err != nil {
		return fmt.Errorf("open music directory: %w", err)
	}
	defer root.Close()

	handler, err := newLibrary(root)
	if err != nil {
		return fmt.Errorf("scan music directory: %w", err)
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	log.Printf("Music library listening on %s", listener.Addr())
	server := http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	return server.Serve(listener)
}

func newLibrary(root *os.Root) (http.Handler, error) {
	var songs []song
	err := fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() || !strings.EqualFold(path.Ext(name), ".mp3") {
			return nil
		}
		file, err := root.Open(filepath.FromSlash(name))
		if err != nil {
			log.Printf("Skipping unreadable music file %s: %v", name, err)
			return nil
		}
		defer file.Close()
		track := song{ID: len(songs) + 1, Key: name, file: filepath.FromSlash(name)}
		if metadata := readSongTags(file); metadata != nil {
			track.Title = strings.TrimSpace(metadata.Title())
			track.Artist = strings.TrimSpace(metadata.Artist())
			track.HasCover = coverType(metadata.Picture()) != ""
		}
		if track.Title == "" {
			track.Title = strings.TrimSuffix(path.Base(name), path.Ext(name))
		}
		if track.Artist == "" {
			track.Artist = "未知歌手"
		}
		songs = append(songs, track)
		return nil
	})
	if err != nil {
		return nil, err
	}

	songsByKey := make(map[string]song, len(songs))
	for _, track := range songs {
		songsByKey[track.Key] = track
	}
	playlists := openPlaylists(root)
	mux := http.NewServeMux()
	mux.Handle("POST /playlists", http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		playlists.edit(w, r, songsByKey)
	})))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		values := r.URL.Query()
		page := struct {
			Query           string
			Songs           []song
			Playlists       []playlist
			Selected        *playlist
			PlaylistIndex   bool
			MissingPlaylist bool
			PlaylistError   bool
			SongAdded       bool
		}{
			Query: strings.TrimSpace(values.Get("q")), Playlists: playlists.snapshot(),
			PlaylistIndex: values.Get("view") == "playlists",
			PlaylistError: playlists.err != nil, SongAdded: values.Get("added") == "1",
		}
		if id := values.Get("playlist"); id != "" {
			for i := range page.Playlists {
				if page.Playlists[i].ID == id {
					page.Selected = &page.Playlists[i]
					break
				}
			}
			if page.Selected == nil {
				page.MissingPlaylist = true
			} else {
				for _, key := range page.Selected.Songs {
					track, exists := songsByKey[key]
					if !exists {
						track = song{Key: key, Title: key}
					}
					page.Songs = append(page.Songs, track)
				}
			}
		} else if !page.PlaylistIndex {
			term := strings.ToLower(page.Query)
			for _, track := range songs {
				if strings.Contains(strings.ToLower(track.Title), term) || strings.Contains(strings.ToLower(track.Artist), term) {
					page.Songs = append(page.Songs, track)
				}
			}
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if page.MissingPlaylist {
			w.WriteHeader(http.StatusNotFound)
		}
		err := libraryPage.Execute(w, page)
		if err != nil {
			log.Printf("Render music library: %v", err)
		}
	})
	mux.HandleFunc("GET /{media}/{id}", func(w http.ResponseWriter, r *http.Request) {
		media := r.PathValue("media")
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 || id > len(songs) || (media != "audio" && media != "cover") {
			http.NotFound(w, r)
			return
		}
		track := songs[id-1]
		if media == "cover" && !track.HasCover {
			http.NotFound(w, r)
			return
		}
		file, err := root.Open(track.file)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if media == "audio" {
			w.Header().Set("Content-Type", "audio/mpeg")
			http.ServeContent(w, r, info.Name(), info.ModTime(), file)
			return
		}
		if metadata := readSongTags(file); metadata != nil {
			picture := metadata.Picture()
			if kind := coverType(picture); kind != "" {
				w.Header().Set("Content-Type", kind)
				http.ServeContent(w, r, "cover", info.ModTime(), bytes.NewReader(picture.Data))
				return
			}
		}
		http.NotFound(w, r)
	})
	return mux, nil
}

func readSongTags(file *os.File) (metadata tag.Metadata) {
	defer func() {
		// A malformed metadata frame must not prevent the rest of the library from loading.
		if recover() != nil {
			metadata = nil
		}
	}()
	// shortcut: read up to 16 MiB for ID3v2 tags, revisit if larger embedded covers are needed.
	metadata, err := tag.ReadID3v2Tags(io.NewSectionReader(file, 0, 16<<20))
	if err != nil {
		metadata, _ = tag.ReadID3v1Tags(file)
	}
	return metadata
}

func coverType(picture *tag.Picture) string {
	if picture != nil {
		switch kind := http.DetectContentType(picture.Data); kind {
		case "image/jpeg", "image/png", "image/gif", "image/webp", "image/bmp", "image/x-icon":
			return kind
		}
	}
	return ""
}
