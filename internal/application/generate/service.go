package generate

import (
	"fmt"

	"github.com/kuzminprog/text_avatar/internal/domain/avatar"
)

type Saver interface {
	Save(avatar.Avatar) (string, error)
}

type Service struct {
	saver Saver
}

// New - создаёт сервис генерации с заданным хранилищем.
func New(s Saver) Service {
	return Service{
		saver: s,
	}
}

// Run - создаёт аватар, сохраняет его и возвращает путь к файлу.
func (s Service) Run(text string, size int) (string, error) {
	a, err := avatar.New(text, size)
	if err != nil {
		return "", err
	}

	path, err := s.saver.Save(a)
	if err != nil {
		return "", fmt.Errorf("сохранение аватара: %w", err)
	}
	return path, nil
}
