package render

import (
	"image"
	"image/color"
	"image/draw"

	"github.com/kuzminprog/text_avatar/internal/domain/avatar"
)

const (
	cell   = 74
	margin = 40
)

var background = color.RGBA{255, 255, 255, 255}

var palette = []color.RGBA{
	{10, 134, 255, 255}, {0, 0, 255, 255}, {255, 0, 255, 255},
	{255, 255, 0, 255}, {255, 0, 0, 255}, {16, 23, 34, 255},
}

// ink - выбирает цвет закрашенных клеток по тону аватара.
func ink(a avatar.Avatar) color.RGBA {
	return palette[int(a.Tone())%len(palette)]
}

// width - вычисляет ширину изображения в пикселях с учётом полей.
func width(a avatar.Avatar) int {
	return a.Size()*cell + 2*margin
}

// forEachFilledCell - передаёт функции рисования координаты левого верхнего угла каждой закрашенной клетки.
func forEachFilledCell(a avatar.Avatar, drawCell func(left, top int)) {
	for y := 0; y < a.Size(); y++ {
		for x := 0; x < a.Size(); x++ {
			if a.Filled(x, y) {
				drawCell(margin+x*cell, margin+y*cell)
			}
		}
	}
}

// raster - рисует общую для PNG и JPEG сетку на белом фоне.
func raster(a avatar.Avatar) *image.RGBA {
	side := width(a)

	img := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.Draw(img, img.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)

	paint := image.NewUniform(ink(a))
	forEachFilledCell(a, func(left, top int) {
		rect := image.Rect(left, top, left+cell, top+cell)
		draw.Draw(img, rect, paint, image.Point{}, draw.Src)
	})
	return img
}
