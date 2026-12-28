package filesystem

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/kuzminprog/text_avatar/internal/domain/avatar"
)

type Encoder func(io.Writer, avatar.Avatar) error

type Store struct {
	dir       string
	extension string
	encode    Encoder
}

// New - настраивает каталог, расширение файла и кодировщик.
func New(dir, extension string, encode Encoder) Store {
	if dir == "" {
		dir = "."
	}
	return Store{
		dir:       dir,
		extension: extension,
		encode:    encode,
	}
}

// Save - записывает аватар во временный файл и переименовывает его после успешной записи.
func (s Store) Save(a avatar.Avatar) (string, error) {
	if err := os.MkdirAll(s.dir, 0o777); err != nil {
		return "", err
	}

	name := fmt.Sprintf("avatar-%d-*.%s", time.Now().Unix(), s.extension)

	file, err := os.CreateTemp(s.dir, name+".part")
	if err != nil {
		return "", err
	}

	encodeErr := s.encode(file, a)
	closeErr := file.Close()
	if err := errors.Join(encodeErr, closeErr); err != nil {
		errRemove := os.Remove(file.Name())
		return "", errors.Join(err, errRemove)
	}

	// Публикуем файл только после успешного кодирования и закрытия.
	path := strings.TrimSuffix(file.Name(), ".part")
	if err := os.Rename(file.Name(), path); err != nil {
		return "", errors.Join(err, os.Remove(file.Name()))
	}
	return path, nil
}
