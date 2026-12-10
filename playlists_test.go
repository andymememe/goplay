package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestSharedPlaylists(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	for _, name := range []string{"b.mp3", "c.mp3"} {
		if err := root.WriteFile(name, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	restart := func() http.Handler {
		t.Helper()
		handler, err := newLibrary(root)
		if err != nil {
			t.Fatal(err)
		}
		return handler
	}
	handler := restart()
	request := func(method, path string, form url.Values, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		if form != nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, res.Code, status, res.Body)
		}
		return res
	}
	edit := func(action, id, name, song string, status int) *httptest.ResponseRecorder {
		t.Helper()
		return request(http.MethodPost, "/playlists", url.Values{
			"action": {action}, "id": {id}, "name": {name}, "song": {song},
		}, status)
	}
	location := edit("create", "", "Commute", "", http.StatusSeeOther).Header().Get("Location")
	playlistURL, err := url.Parse(location)
	if err != nil || playlistURL.Query().Get("playlist") == "" {
		t.Fatalf("invalid playlist location %q: %v", location, err)
	}
	id := playlistURL.Query().Get("playlist")
	edit("add", id, "", "c.mp3", http.StatusSeeOther)
	edit("add", id, "", "b.mp3", http.StatusSeeOther)
	edit("add", id, "", "c.mp3", http.StatusSeeOther)
	edit("add", id, "", "../outside.mp3", http.StatusBadRequest)
	edit("rename", id, "Morning commute", "", http.StatusSeeOther)
	index := request(http.MethodGet, "/?view=playlists", nil, http.StatusOK).Body.String()
	_, playlistLink, found := strings.Cut(index, `<a href="`+location+`">`)
	linkContents, _, closed := strings.Cut(playlistLink, "</a>")
	if !found || !closed || !strings.Contains(linkContents, "Morning commute") || strings.Contains(index, "data-audio=") {
		t.Fatal("playlist index did not link to the saved playlist or displayed tracks")
	}
	addFromPlaylist := request(http.MethodPost, "/playlists", url.Values{
		"action": {"add"}, "id": {id}, "song": {"c.mp3"}, "fromPlaylist": {id},
	}, http.StatusSeeOther)
	if got := addFromPlaylist.Header().Get("Location"); got != "/?added=1&playlist="+id {
		t.Fatalf("add from playlist redirected to %q", got)
	}

	req := httptest.NewRequest(http.MethodPost, "/playlists", strings.NewReader("action=delete&id="+id))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("cross-site update: got %d, want 403", res.Code)
	}

	if err := root.WriteFile("a.mp3", []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	handler = restart()
	page := request(http.MethodGet, location, nil, http.StatusOK).Body.String()
	c := strings.Index(page, `data-audio="/audio/3" data-title="c"`)
	b := strings.Index(page, `data-audio="/audio/2" data-title="b"`)
	if !strings.Contains(page, "<h1>Morning commute</h1>") || c < 0 || b <= c ||
		strings.Count(page, `data-title="c"`) != 1 || strings.Contains(page, `data-title="a"`) {
		t.Fatal("playlist name, track identity, or order changed after rescanning")
	}
	if err := root.Rename("c.mp3", "c.hidden"); err != nil {
		t.Fatal(err)
	}
	handler = restart()
	page = request(http.MethodGet, location, nil, http.StatusOK).Body.String()
	if !strings.Contains(page, "<strong>c.mp3</strong>") || !strings.Contains(page, "無法播放") || strings.Contains(page, `data-title="c"`) {
		t.Fatal("missing track was not shown as unavailable")
	}
	edit("remove", id, "", "c.mp3", http.StatusSeeOther)
	handler = restart()
	page = request(http.MethodGet, location, nil, http.StatusOK).Body.String()
	if strings.Contains(page, "c.mp3") || !strings.Contains(page, `data-title="b"`) {
		t.Fatal("track removal did not preserve remaining tracks")
	}
	deletion := request(http.MethodPost, "/playlists", url.Values{
		"action": {"delete"}, "id": {id}, "view": {"playlists"},
	}, http.StatusSeeOther)
	if got := deletion.Header().Get("Location"); got != "/?view=playlists" {
		t.Fatalf("delete redirected to %q", got)
	}
	handler = restart()
	request(http.MethodGet, location, nil, http.StatusNotFound)
	if body := request(http.MethodGet, "/audio/2", nil, http.StatusOK).Body.String(); body != "b.mp3" {
		t.Fatalf("playlist deletion changed the audio file: %q", body)
	}
}

func TestPlaylistStorageFailure(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	store := openPlaylists(root)
	initial := []playlist{{ID: "test", Name: "Saved name"}}
	if err := store.save(initial); err != nil {
		t.Fatal(err)
	}
	if err := root.Rename(playlistFile, "backup.json"); err != nil {
		t.Fatal(err)
	}
	if err := root.Mkdir(playlistFile, 0700); err != nil {
		t.Fatal(err)
	}
	form := url.Values{"action": {"rename"}, "id": {"test"}, "name": {"New name"}}
	req := httptest.NewRequest(http.MethodPost, "/playlists", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res := httptest.NewRecorder()
	store.edit(res, req, nil)
	if res.Code != http.StatusInternalServerError || store.snapshot()[0].Name != "Saved name" {
		t.Fatalf("unsaved edit was reported or published as successful: HTTP %d", res.Code)
	}
	backup, err := root.ReadFile("backup.json")
	if err != nil || !strings.Contains(string(backup), `"name":"Saved name"`) {
		t.Fatalf("previously saved data was not preserved: %s, %v", backup, err)
	}
	if err := root.Remove(playlistFile); err != nil {
		t.Fatal(err)
	}
	const malformed = `[{broken]`
	if err := root.WriteFile(playlistFile, []byte(malformed), 0600); err != nil {
		t.Fatal(err)
	}
	handler, err := newLibrary(root)
	if err != nil {
		t.Fatal(err)
	}
	form = url.Values{"action": {"create"}, "name": {"Would overwrite"}}
	req = httptest.NewRequest(http.MethodPost, "/playlists", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res = httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("editing unreadable playlists returned HTTP %d", res.Code)
	}
	contents, err := root.ReadFile(playlistFile)
	if err != nil || string(contents) != malformed {
		t.Fatalf("unreadable playlist data was overwritten: %q, %v", contents, err)
	}
}
