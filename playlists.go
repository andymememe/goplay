package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

const playlistFile = ".goplay-playlists.json"

type playlist struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Songs []string `json:"songs"`
}

type playlistStore struct {
	root *os.Root
	mu   sync.Mutex
	list []playlist
	err  error
}

func openPlaylists(root *os.Root) *playlistStore {
	store := &playlistStore{root: root}
	info, err := root.Lstat(playlistFile)
	if errors.Is(err, os.ErrNotExist) {
		return store
	}
	if err == nil && !info.Mode().IsRegular() {
		err = errors.New("playlist storage is not a regular file")
	}
	if err == nil {
		var contents []byte
		contents, err = root.ReadFile(playlistFile)
		if err == nil {
			err = json.Unmarshal(contents, &store.list)
		}
	}
	if err == nil {
		ids := make(map[string]bool)
		if store.list == nil {
			err = errors.New("expected a playlist array")
		}
		for _, list := range store.list {
			if list.ID == "" || list.Name == "" || ids[list.ID] {
				err = errors.New("invalid playlist ID or name")
				break
			}
			ids[list.ID] = true
		}
	}
	if err != nil {
		log.Printf("Read playlists: %v", err)
		store.list, store.err = nil, err
	}
	return store
}

func (s *playlistStore) snapshot() []playlist {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.list
}

func (s *playlistStore) save(next []playlist) error {
	name := playlistFile + "." + rand.Text() + ".tmp"
	file, err := s.root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer s.root.Remove(name)
	err = json.NewEncoder(file).Encode(next)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := s.root.Rename(name, playlistFile); err != nil {
		return err
	}
	s.list = next
	return nil
}

func (s *playlistStore) edit(w http.ResponseWriter, r *http.Request, songs map[string]song) {
	r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "無法讀取播放清單操作。", http.StatusBadRequest)
		return
	}
	action := r.PostForm.Get("action")
	id := r.PostForm.Get("id")
	name := strings.TrimSpace(r.PostForm.Get("name"))
	key := r.PostForm.Get("song")
	if (action == "create" || action == "rename") && (name == "" || utf8.RuneCountInString(name) > 100) {
		http.Error(w, "請輸入 1 至 100 字的播放清單名稱。", http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		http.Error(w, "無法讀取已儲存的播放清單。", http.StatusServiceUnavailable)
		return
	}
	index := slices.IndexFunc(s.list, func(list playlist) bool { return list.ID == id })
	if action != "create" && index < 0 {
		http.Error(w, "找不到這張播放清單。", http.StatusNotFound)
		return
	}

	next := slices.Clone(s.list)
	query := url.Values{}
	switch action {
	case "create":
		id = rand.Text()
		next = append(next, playlist{ID: id, Name: name})
	case "rename":
		next[index].Name = name
	case "delete":
		next = slices.Delete(next, index, index+1)
		id = ""
		if r.PostForm.Get("view") == "playlists" {
			query.Set("view", "playlists")
		}
	case "add":
		if _, ok := songs[key]; !ok {
			http.Error(w, "找不到這首歌曲。", http.StatusBadRequest)
			return
		}
		if !slices.Contains(next[index].Songs, key) {
			next[index].Songs = append(slices.Clone(next[index].Songs), key)
		}
		id = r.PostForm.Get("fromPlaylist")
		if !slices.ContainsFunc(next, func(list playlist) bool { return list.ID == id }) {
			id = ""
		}
		query.Set("added", "1")
		if search := r.PostForm.Get("q"); search != "" {
			query.Set("q", search)
		}
	case "remove":
		if position := slices.Index(next[index].Songs, key); position >= 0 {
			next[index].Songs = slices.Delete(slices.Clone(next[index].Songs), position, position+1)
		}
	default:
		http.Error(w, "無法辨識播放清單操作。", http.StatusBadRequest)
		return
	}
	if err := s.save(next); err != nil {
		log.Printf("Save playlists: %v", err)
		http.Error(w, "無法儲存播放清單，請檢查曲庫資料夾的寫入權限。", http.StatusInternalServerError)
		return
	}
	if id != "" {
		query.Set("playlist", id)
	}
	destination := "/"
	if len(query) > 0 {
		destination = fmt.Sprintf("/?%s", query.Encode())
	}
	http.Redirect(w, r, destination, http.StatusSeeOther)
}
