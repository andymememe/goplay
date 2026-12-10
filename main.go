package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	music := flag.String("music", "", "music library directory")
	listen := flag.String("listen", "127.0.0.1:8080", "web listen address")
	flag.Parse()
	if flag.NArg() != 0 || (flag.NFlag() != 0 && *music == "") {
		flag.Usage()
		os.Exit(2)
	}
	if *music != "" {
		log.Fatal(runLibrary(*music, *listen))
	}

	var filename string
	var cmd string

	quitted := false

	CreateMainUI()

	for !quitted {
		cmd = ShowCmdPrompt()
		switch cmd {
		case "File Selection":
			filename = ShowFilePrompt(getFileList())
			for isDir(filename) {
				err := os.Chdir(filename)
				if err != nil {
					log.Fatalln(err)
				}
				CallClear()
				filename = ShowFilePrompt(getFileList())
			}
			fmt.Println(filename)
		case "Quit":
			quitted = true
		}
		CallClear()
	}
}

func getFileList() []string {
	filelist := []string{
		"..",
	}

	files, err := os.ReadDir("./")
	if err != nil {
		log.Fatal(err)
	}

	for _, aFile := range files {
		if isDir(aFile.Name()) {
			filelist = append(filelist, aFile.Name())
		} else {
			filelist = append(filelist, aFile.Name())
		}
	}

	return filelist
}

func isDir(filename string) bool {
	fi, err := os.Stat(filename)
	if err != nil {
		log.Fatal(err)
	}

	switch mode := fi.Mode(); {
	case mode.IsDir():
		return true
	default:
		return false
	}
}
