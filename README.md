# goplay
Music Player with Golang.

## Getting started

Install Go 1.27.5 or later. From the repository root, start the terminal UI:

```sh
go run .
```

## Web music library

Start the web library with an MP3 folder:

```sh
go run . -music "G:\Music"
```

Open <http://127.0.0.1:8080> on the computer running goplay. The server scans the folder and its subfolders at startup. Restart it to pick up changes to the library.

To use a phone or another computer on the same network, listen on the server computer's LAN address. For example, if that computer uses `192.168.1.20`:

```sh
go run . -music "G:\Music" -listen 192.168.1.20:8080
```

Open `http://192.168.1.20:8080` from both devices. Anyone who can reach that address can browse and play the library.

## Shared playlists

Create a playlist on the library page, then use a song's **加入清單** menu to add it. Open the playlist to rename it, remove songs, or start playback. When a song finishes, the player continues to the next available track in that playlist and stops at the end.

Open or reload the library on another device to see saved changes. Anyone who can reach the service can edit the playlists. The server saves them in `.goplay-playlists.json` inside the selected music folder, so editing requires write access to that folder. Keep that file when backing up the library. If a track is moved or renamed, restart to rescan the folder and add the track at its new location.

## Checks

```sh
go test ./...
```
