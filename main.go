package main

import (
	"embed"
	"io/fs"
	"log"

	"goshare/server"
)

//go:embed dist
var static embed.FS

func main() {
	ui, err := fs.Sub(static, "dist")
	if err != nil {
		log.Fatal(err)
	}
	server.Run(ui)
}
