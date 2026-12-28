package main

import (
	"os"

	"github.com/kuzminprog/text_avatar/internal/adapters/inbound/cli"
	"github.com/kuzminprog/text_avatar/internal/adapters/outbound/filesystem"
	"github.com/kuzminprog/text_avatar/internal/adapters/outbound/render"
	"github.com/kuzminprog/text_avatar/internal/application/generate"
)

// main - запускает CLI и передаёт системе код завершения.
func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr, resolve))
}

// resolve - подбирает генератор для формата и каталога вывода.
func resolve(format, dir string) (cli.Generator, bool) {
	var encode filesystem.Encoder
	switch format {
	case "png":
		encode = render.PNG
	case "jpeg", "jpg":
		encode = render.JPEG
	case "svg":
		encode = render.SVG
	default:
		return nil, false
	}
	return generate.New(filesystem.New(dir, format, encode)), true
}
