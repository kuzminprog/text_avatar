package render

import (
	"image/color"

	"github.com/kuzminprog/text_avatar/internal/avatar"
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

func ink(a avatar.Avatar) color.RGBA {
	return palette[int(a.Tone())%len(palette)]
}

func wigth(a avatar.Avatar) int {
	return a.Size()*cell + 2*margin
}

func forEachFilledCell(a avatar.Avatar, drawCell func(left, top int)) {
	for y := 0; y < a.Size(); y++ {
		for x := 0; x < a.Size(); x++ {
			if a.Filled(x, y) {
				drawCell(margin+x*cell, margin+y*cell)
			}
		}
	}
}
