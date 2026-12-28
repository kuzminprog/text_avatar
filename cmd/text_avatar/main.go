package main

import (
	"os"

	"github.com/kuzminprog/text_avatar/internal/adapter/cli"
	"github.com/kuzminprog/text_avatar/internal/generate"
	"github.com/kuzminprog/text_avatar/internal/local"
	"github.com/kuzminprog/text_avatar/internal/render"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr, services))
}

func services(dir string) map[string]generate.Service {
	return map[string]generate.Service{
		"png": generate.New(local.New(dir, "png", render.PNG)),
	}
}
