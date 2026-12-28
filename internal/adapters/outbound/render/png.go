package render

import (
	"image/png"
	"io"

	"github.com/kuzminprog/text_avatar/internal/domain/avatar"
)

// PNG - рисует аватар и записывает изображение в формате PNG.
func PNG(w io.Writer, a avatar.Avatar) error {
	return png.Encode(w, raster(a))
}
