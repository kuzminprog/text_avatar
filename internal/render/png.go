package render

import (
	"image"
	"image/draw"
	"image/png"
	"io"

	"github.com/kuzminprog/text_avatar/internal/avatar"
)

func PNG(w io.Writer, a avatar.Avatar) error {
	side := wigth(a)

	img := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.Draw(img, img.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)

	paint := image.NewUniform(ink(a))
	forEachFilledCell(a, func(left, top int) {
		rect := image.Rect(left, top, left+cell, top+cell)
		draw.Draw(img, rect, paint, image.Point{}, draw.Src)
	})
	return png.Encode(w, img)
}
