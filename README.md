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

## Checks

```sh
go test ./...
```
