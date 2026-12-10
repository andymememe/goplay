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

Select the music-list icon (**播放清單**) and use **+** to create a playlist. Open the ellipsis beside a song (**歌曲操作**), choose the playlist, and select **加入播放清單**. Open a playlist to rename it with the pencil, remove songs, or start playback. Use the search box from any view to find songs by title or artist.

The bottom player keeps playing while you search, browse, and edit playlists in the same tab. Select the four-corner icon (**展開播放器**) for a larger cover, then select the back arrow or press Esc to return. To play a song later, choose **加入待播** from its **歌曲操作** menu. Select the music-list icon in the player (**待播**) to see, reorder, or remove queued songs. The player finishes the manual queue before resuming the original playlist in its order when you started playing it. A song picked from the library or search results plays on its own unless you've queued more songs. Refreshing the page resets playback and the queue.

Open or reload the library on another device to see saved changes. Anyone who can reach the service can edit the playlists. The server saves them in `.goplay-playlists.json` inside the selected music folder, so editing requires write access to that folder. Keep that file when backing up the library. If a track is moved or renamed, restart to rescan the folder and add the track at its new location.

## Checks

```sh
go test ./...
```
