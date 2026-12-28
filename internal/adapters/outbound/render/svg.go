package render

import (
	"bufio"
	"fmt"
	"io"

	"github.com/kuzminprog/text_avatar/internal/domain/avatar"
)

// SVG - записывает фон и закрашенные клетки аватара в формате SVG.
func SVG(w io.Writer, a avatar.Avatar) error {
	out := bufio.NewWriter(w)
	side := width(a)
	paint := ink(a)

	fmt.Fprintf(out, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n", side, side, side, side)
	fmt.Fprintf(out, "  <rect width=\"100%%\" height=\"100%%\" fill=\"#%02x%02x%02x\"/>\n", background.R, background.G, background.B)
	fmt.Fprintf(out, "  <g fill=\"#%02x%02x%02x\" shape-rendering=\"crispEdges\">\n", paint.R, paint.G, paint.B)
	forEachFilledCell(a, func(left, top int) {
		fmt.Fprintf(out, "    <rect x=\"%d\" y=\"%d\" width=\"%d\" height=\"%d\"/>\n", left, top, cell, cell)
	})
	fmt.Fprintln(out, "  </g>\n</svg>")
	return out.Flush()
}
