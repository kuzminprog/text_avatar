package avatar

import (
	"crypto/sha256"
	"errors"
	"strings"
)

const (
	MinSize = 5
	MaxSize = 21

	// Последний байт хеша задает цвет
	patternBytes = sha256.Size - 1
)

var (
	ErrSize  = errors.New("размер должен быть нечетным числом от 5 до 21")
	ErrEmpty = errors.New("текст не может быть пустым")
)

type Avatar struct {
	cells [][]bool
	tone  byte
}

// New - проверяет размер и создаёт аватар по тексту без учёта регистра.
func New(text string, size int) (Avatar, error) {
	if size < MinSize || size > MaxSize || size%2 == 0 {
		return Avatar{}, ErrSize
	}

	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" {
		return Avatar{}, ErrEmpty
	}

	hash := sha256.Sum256([]byte(text))

	return Avatar{
		cells: generate(hash, size),
		tone:  hash[patternBytes],
	}, nil
}

// generate - строит зеркально симметричную сетку по хешу текста.
func generate(hash [sha256.Size]byte, size int) [][]bool {
	grid := make([][]bool, size)
	center := size / 2
	index := 0
	empty := true

	for y := range grid {
		row := make([]bool, size)
		grid[y] = row

		for x := 0; x <= center; x++ {
			filled := hash[index]%2 == 1
			hash[index] /= 2
			index = (index + 1) % patternBytes

			if !filled {
				continue
			}

			mirrorX := size - 1 - x
			row[x] = true
			row[mirrorX] = true
			empty = false
		}
	}
	if empty {
		grid[center][center] = true
	}
	return grid
}

// Size - возвращает длину стороны сетки в клетках.
func (a *Avatar) Size() int {
	return len(a.cells)
}

// Tone - возвращает значение для выбора цвета из палитры.
func (a *Avatar) Tone() byte {
	return a.tone
}

// Filled - показывает, закрашена ли клетка с координатами x и y.
func (a *Avatar) Filled(x, y int) bool {
	return a.cells[y][x]
}
