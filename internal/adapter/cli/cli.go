package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/kuzminprog/text_avatar/internal/generate"
)

type Services func(dir string) map[string]generate.Service

func Run(args []string, out, errOut io.Writer, services Services) int {
	flags := flag.NewFlagSet("avatar", flag.ContinueOnError)
	flags.SetOutput(errOut)

	size := flags.Int("size", 9, "нечетная сторона сетки от 5 до 21")
	format := flags.String("format", "png", "формат файла")
	dir := flags.String("out", ".", "каталог для аватара")
	text := flags.String("text", "sdfjsdfj", "Текст")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if flags.NArg() == 0 {
		flags.Usage()
		return 2
	}

	serivce, ok := services(*dir)[*format]
	if !ok {
		return 2
	}

	path, err := serivce.Run(*text, *size)
	if err != nil {
		fmt.Printf("плохо: %v", err)
	}

	fmt.Fprintf(out, "%s - %s\n", *text, path)
	return 0
}
