package picker

import (
	"image"
	"math"
	"strings"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/canvas"
	uv "github.com/charmbracelet/ultraviolet"
)

// motionIntros make the picker arrive as an object with weight.
var motionIntros = []intro{
	{
		name:     "motion-line",
		about:    "a line spreads out, then opens down",
		duration: 380 * time.Millisecond,
		screen: func(c introContext, picker bloom.Child) bloom.Child {
			if c.t >= 1 {
				return picker
			}
			return bloom.Transition(c.t, picker, motionGrow{})
		},
	},
}

// motionBackPeak is how far past 1 motionBack goes at most.
const motionBackPeak = 0.1

// motionBack eases out and overshoots by a tenth, as anim.OutBack does.
func motionBack(t float64) float64 {
	const c1, c3 = 1.70158, 2.70158
	u := min(max(t, 0), 1) - 1
	return 1 + c3*u*u*u + c1*u*u
}

// motionGrow draws a node in a rectangle that grows from the middle of what
// it draws to its full size: first a line spreads to the full width, then
// it opens down. The rectangle shows the node's corners and edges, cropped
// at the middle, so boxes keep their borders. It opens a row past its
// height into the blank margin around what the node draws, stretching the
// borders across the gap that opens in the middle, and settles back.
type motionGrow struct{}

// motionCell is a cell of a node as it was drawn, before an effect moved it.
type motionCell struct {
	c       uv.Cell
	visible bool
}

// Apply implements fx.Effect.
func (motionGrow) Apply(s *canvas.Surface, t float64) {
	if t >= 1 {
		return
	}
	ink := motionInk(s)
	if ink.Empty() {
		return
	}
	across, down := motionScale(t)
	dw := motionSpan(ink.Dx(), min(ink.Min.X, s.Width()-ink.Max.X), across)
	dh := max(motionSpan(ink.Dy(), min(ink.Min.Y, s.Height()-ink.Max.Y), down), 1)

	w := ink.Dx()
	src := make([]motionCell, w*ink.Dy())
	for y := range ink.Dy() {
		for x := range w {
			at := ink.Min.Add(image.Pt(x, y))
			src[y*w+x] = motionCell{*s.Cell(at.X, at.Y), s.Visible(at.X, at.Y)}
		}
	}
	for at := range s.Cells() {
		s.Hide(at.X, at.Y)
	}
	if dw <= 0 || dh <= 0 {
		return
	}
	seamX, seamY := motionSeams(src, w, ink.Dy())
	left := ink.Min.X + (w-dw)/2
	top := ink.Min.Y + (ink.Dy()-dh)/2
	for y := range dh {
		sy, gapY := motionSlice(y, dh, ink.Dy(), seamY)
		covered := 0
		for x := range dw {
			if x < covered {
				continue
			}
			sx, gapX := motionSlice(x, dw, w, seamX)
			from := src[sy*w+sx]
			if !from.visible || from.c.Width == 0 {
				continue
			}
			c := from.c
			// A gap opened by an overshoot carries on the borders that
			// cross it and is blank elsewhere.
			if (gapX && (gapY || !motionLine(c.Content, motionAcross))) || (gapY && !motionLine(c.Content, motionDown)) {
				c = uv.Cell{Content: " ", Width: 1, Style: uv.Style{Bg: c.Style.Bg}}
			}
			s.Set(left+x, top+y, &c)
			covered = x + max(c.Width, 1)
		}
	}
}

// Moves reports that motionGrow moves a node's cells.
func (motionGrow) Moves() bool { return true }

// motionScale is the size across and down at t, as a share of the full
// size. Only the height goes above 1: a gap opened across would split
// words, and one opened down falls between boxes.
func motionScale(t float64) (across, down float64) {
	const split = 0.3
	if t < split {
		return anim.OutCubic(t / split), 0
	}
	return 1, motionBack((t - split) / (1 - split))
}

// motionSlice is the cell of size cells that cell i of n shows: the cells
// before the seam show the start, cut short in proportion, and the rest
// the end. When n is past size, the cells between are a gap, which shows
// the cell before the seam.
func motionSlice(i, n, size, seam int) (int, bool) {
	// Both ends show from two cells on, and the start alone in one.
	front := min(max(int(math.Round(float64(n)*float64(seam)/float64(size))), 1), max(n-1, 1))
	if n > size {
		front = seam
	}
	switch {
	case i < front:
		return min(i, size-1), false
	case i >= n-(size-front):
		return max(size-(n-i), 0), false
	}
	return max(front-1, 0), true
}

// motionSeams are the column and the row near the middle of a node's cells
// where it splits to grow: the column that cuts the fewest words in two,
// and the row that cuts the fewest boxes, such as one between boxes.
func motionSeams(src []motionCell, w, h int) (x, y int) {
	text := func(c motionCell) bool {
		return c.visible && c.c.Content != " " && c.c.Content != "" &&
			!motionLine(c.c.Content, motionAcross) && !motionLine(c.c.Content, motionDown)
	}
	best := func(size int, cut func(at int) int) int {
		seam, least := size/2, -1
		for at := max(size/4, 1); at <= min(size-size/4, size-1); at++ {
			n := cut(at)
			if least < 0 || n < least || n == least && motionNearer(at, seam, size/2) {
				seam, least = at, n
			}
		}
		return seam
	}
	x = best(w, func(at int) int {
		n := 0
		for row := range h {
			// A seam before at cuts the text on both sides of it.
			if at > 0 && text(src[row*w+at-1]) && text(src[row*w+at]) {
				n++
			}
		}
		return n
	})
	y = best(h, func(at int) int {
		n := 0
		for col := range w {
			// A box goes on below a row with a side or a top corner in it.
			if above := src[(at-1)*w+col].c.Content; motionLine(above, motionDown+"╭╮") {
				n++
			}
		}
		return n
	})
	return x, y
}

// motionNearer reports whether a is nearer to mid than b is.
func motionNearer(a, b, mid int) bool {
	return math.Abs(float64(a-mid)) < math.Abs(float64(b-mid))
}

// motionAcross and motionDown are the glyphs of lines that run across and
// down, which a gap in a border carries on.
const (
	motionAcross = "─━═╌┄"
	motionDown   = "│┃║╎┆"
)

func motionLine(glyph, lines string) bool {
	return glyph != "" && strings.Contains(lines, glyph)
}

// motionSpan is how many cells a node of size cells takes at share p, past
// size by up to margin cells each side in an overshoot.
func motionSpan(size, margin int, p float64) int {
	if p <= 1 {
		return min(int(math.Round(float64(size)*p)), size)
	}
	over := min((p-1)/motionBackPeak, 1)
	return size + 2*int(math.Round(over*float64(margin)))
}

// motionInk is the smallest rectangle holding every cell a surface draws
// with a glyph or a background, which leaves out a blank margin.
func motionInk(s *canvas.Surface) image.Rectangle {
	var ink image.Rectangle
	for at, c := range s.Cells() {
		if (c.Content == " " || c.Content == "") && c.Style.Bg == nil {
			continue
		}
		ink = ink.Union(image.Rectangle{Min: at, Max: at.Add(image.Pt(max(c.Width, 1), 1))})
	}
	return ink
}
