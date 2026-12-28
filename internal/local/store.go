package local

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/kuzminprog/text_avatar/internal/avatar"
)

type Encoder func(io.Writer, avatar.Avatar) error

type Store struct {
	dir       string
	extension string
	encode    Encoder
}

func New(dir, extension string, encede Encoder) Store {
	if dir == "" {
		dir = "."
	}
	return Store{
		dir:       dir,
		extension: extension,
		encode:    encede,
	}
}

func (s Store) Save(a avatar.Avatar) (string, error) {
	if err := os.MkdirAll(s.dir, 0777); err != nil {
		return "", err
	}

	time := time.Now()
	name := fmt.Sprintf("avatar-%d.%s", time.Unix(), s.extension)

	file, err := os.CreateTemp(s.dir, name)
	if err != nil {
		return "", err
	}

	encodeErr := s.encode(file, a)
	closeErr := file.Close()
	if err := errors.Join(encodeErr, closeErr); err != nil {
		errRemove := os.Remove(file.Name())
		return "", errors.Join(err, errRemove)
	}

	return file.Name(), nil
}
