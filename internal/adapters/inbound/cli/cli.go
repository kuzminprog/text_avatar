package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/kuzminprog/text_avatar/internal/domain/avatar"
)

// Generator - входной порт сценария генерации аватара.
type Generator interface {
	Run(text string, size int) (string, error)
}

// Resolve - выбирает настроенный сценарий для указанного формата и каталога.
type Resolve func(format, dir string) (Generator, bool)

// Run - разбирает аргументы, запускает генерацию и возвращает код завершения.
func Run(args []string, out, errOut io.Writer, resolve Resolve) int {
	flags := flag.NewFlagSet("text_avatar", flag.ContinueOnError)
	flags.SetOutput(errOut)

	size := flags.Int("size", 9, "нечетная сторона сетки от 5 до 21")
	format := flags.String("format", "png", "формат файла (png, svg, jpeg или jpg)")
	dir := flags.String("out", ".", "каталог для аватара")
	text := flags.String("text", "", "текст для генерации аватара (обязательно)")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	// Сохраняем совместимость с вызовами, заканчивающимися на generate.
	if flags.NArg() > 1 || (flags.NArg() == 1 && flags.Arg(0) != "generate") {
		fmt.Fprintf(errOut, "лишние аргументы: %q\n", flags.Args())
		return 2
	}

	service, ok := resolve(*format, *dir)
	if !ok {
		fmt.Fprintf(errOut, "неподдерживаемый формат: %q\n", *format)
		return 2
	}

	path, err := service.Run(*text, *size)
	if err != nil {
		switch {
		case errors.Is(err, avatar.ErrEmpty):
			fmt.Fprintf(errOut, "-text: %v\n", err)
			return 2
		case errors.Is(err, avatar.ErrSize):
			fmt.Fprintf(errOut, "-size: %v\n", err)
			return 2
		default:
			fmt.Fprintln(errOut, err)
			return 1
		}
	}

	if _, err := fmt.Fprintf(out, "%s - %s\n", *text, path); err != nil {
		fmt.Fprintf(errOut, "аватар сохранён в %q, ошибка вывода: %v\n", path, err)
		return 1
	}
	return 0
}
