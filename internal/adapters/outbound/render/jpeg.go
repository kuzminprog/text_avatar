package render

import (
	"image/jpeg"
	"io"

	"github.com/kuzminprog/text_avatar/internal/domain/avatar"
)

// JPEG - записывает аватар в формате JPEG с качеством 100.
func JPEG(w io.Writer, a avatar.Avatar) error {
	return jpeg.Encode(w, raster(a), &jpeg.Options{Quality: 100})
}
