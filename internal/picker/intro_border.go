package picker

import (
	"image"
	"image/color"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/canvas"
	uv "github.com/charmbracelet/ultraviolet"
)

// borderIntros lead with the panels' frames: the borders do the entrance,
// and what is inside them follows.
var borderIntros = []intro{
	{
		name:     "border-trace",
		about:    "each frame draws itself, then fills in",
		duration: 420 * time.Millisecond,
		box: func(c introContext, part introPart, box bloom.BoxNode) bloom.BoxNode {
			if c.t >= 1 {
				return box
			}
			at := anim.OutCubic(borderStagger(c.t, part, 0.12, 0.7))
			return box.BorderFx(c.t, borderHead{At: at, Length: 6, Color: skyColor, Alt: textColor})
		},
		part: func(c introContext, part introPart, node bloom.Child) bloom.Child {
			if c.t >= 1 {
				return node
			}
			if part == introFooter {
				return bloom.Transition(c.t, node, borderFadeAll{Shown: borderWindow(c.t, 0.6, 1)})
			}
			at := anim.OutCubic(borderStagger(c.t, part, 0.12, 0.7))
			inside := borderWindow(borderStagger(c.t, part, 0.12, 0.76), 0.55, 1)
			return bloom.Transition(c.t, node, borderTrace{At: at, Inside: inside})
		},
	},
	{
		name:     "border-corners",
		about:    "corners first, then the sides join up",
		duration: 340 * time.Millisecond,
		box: func(c introContext, part introPart, box bloom.BoxNode) bloom.BoxNode {
			if c.t >= 1 {
				return box
			}
			grow := anim.OutCubic(borderStagger(c.t, part, 0.08, 0.7))
			return box.BorderFx(c.t, borderCornerTips{Grow: grow, Color: skyColor, Alt: textColor})
		},
		part: func(c introContext, part introPart, node bloom.Child) bloom.Child {
			if c.t >= 1 {
				return node
			}
			if part == introFooter {
				return bloom.Transition(c.t, node, borderFadeAll{Shown: borderWindow(c.t, 0.55, 1)})
			}
			grow := anim.OutCubic(borderStagger(c.t, part, 0.08, 0.7))
			inside := anim.OutQuad(borderWindow(borderStagger(c.t, part, 0.08, 0.84), 0.55, 1))
			return bloom.Transition(c.t, node, borderCorners{Grow: grow, Inside: inside})
		},
	},
}

// borderWindow is how far t is through the window from start to end, from 0
// to 1.
func borderWindow(t, start, end float64) float64 {
	return min(max((t-start)/(end-start), 0), 1)
}

// borderStagger is a panel's own progress, each starting step after the one
// before it, the filter first, and each taking span of the whole.
func borderStagger(t float64, part introPart, step, span float64) float64 {
	start := step * float64(part)
	if part == introFooter {
		start = 0
	}
	return borderWindow(t, start, start+span)
}

// borderWalk calls fn for each cell around the edge of a w by h box,
// clockwise from the top-left corner, as bloom's border effects walk it,
// with i its place along the edge, of n.
func borderWalk(w, h int, fn func(x, y, i, n int)) {
	if w <= 0 || h <= 0 {
		return
	}
	n := 2*(w+h) - 4
	switch {
	case h == 1:
		n = w
	case w == 1:
		n = h
	}
	for x := range w {
		fn(x, 0, x, n)
	}
	for y := 1; y < h; y++ {
		fn(w-1, y, w-1+y, n)
	}
	if w > 1 && h > 1 {
		for x := w - 2; x >= 0; x-- {
			fn(x, h-1, w+h-2+w-1-x, n)
		}
		for y := h - 2; y > 0; y-- {
			fn(0, y, 2*w+h-3+h-1-y, n)
		}
	}
}

// borderFadeCell fades the cell at x, y in from the background, shown from
// 0 (hidden) to 1 (as it is). Cells in palette colors are hidden, then faint,
// as previewFade does, so a blend never lands on a palette color.
func borderFadeCell(s *canvas.Surface, x, y int, c *uv.Cell, shown float64) {
	switch {
	case shown >= 1:
		return
	case shown <= 0:
		s.Hide(x, y)
		return
	}
	if isPalette(c.Style.Fg) || isPalette(c.Style.Bg) {
		if shown < 0.5 {
			s.Hide(x, y)
		} else {
			c.Style.Attrs |= uv.AttrFaint
		}
		return
	}
	c.Style.Fg = offPalette(s.Mix(s.Fg(c), s.Env.Bg, 1-shown))
	if c.Style.Bg != nil {
		c.Style.Bg = offPalette(s.Mix(s.Bg(c), s.Env.Bg, 1-shown))
	}
}

// borderFadeInside fades in what is inside a box's border.
func borderFadeInside(s *canvas.Surface, shown float64) {
	if shown >= 1 {
		return
	}
	inner := s.Sub(image.Rect(1, 1, s.Width()-1, s.Height()-1))
	for at, c := range inner.Cells() {
		borderFadeCell(inner, at.X, at.Y, c, shown)
	}
}

// borderFadeAll fades in a part with no box, such as the footer.
type borderFadeAll struct{ Shown float64 }

// Apply implements fx.Effect.
func (e borderFadeAll) Apply(s *canvas.Surface, _ float64) {
	if e.Shown >= 1 {
		return
	}
	for at, c := range s.Cells() {
		borderFadeCell(s, at.X, at.Y, c, e.Shown)
	}
}

// borderTrace shows a box's edge, its border and what is on it, from the
// top-left corner clockwise as At goes from 0 to 1, and fades in what is
// inside it by Inside.
type borderTrace struct{ At, Inside float64 }

// Apply implements fx.Effect.
func (e borderTrace) Apply(s *canvas.Surface, _ float64) {
	if e.At < 1 {
		borderWalk(s.Width(), s.Height(), func(x, y, i, n int) {
			if float64(i) >= e.At*float64(n) {
				s.Hide(x, y)
			}
		})
	}
	borderFadeInside(s, e.Inside)
}

// borderHead lights the edge behind a head at At of the way around it,
// clockwise from the top-left corner, with a tail Length cells long fading
// back to the edge's own color. An edge already in Color is lit in Alt.
type borderHead struct {
	At         float64
	Length     int
	Color, Alt color.Color
}

// Apply implements fx.Effect.
func (e borderHead) Apply(s *canvas.Surface, _ float64) {
	if e.At >= 1 {
		return
	}
	length := float64(max(e.Length, 1))
	borderWalk(s.Width(), s.Height(), func(x, y, i, n int) {
		behind := e.At*float64(n) - float64(i)
		if behind < 0 || behind >= length || !s.Visible(x, y) {
			return
		}
		k := 1 - behind/length
		borderLight(s, s.Cell(x, y), e.Color, e.Alt, k*k*(3-2*k))
	})
}

// borderLight moves cell c's color k of the way toward to, or toward alt
// when it is already in to, such as the focused panel's border in the accent.
func borderLight(s *canvas.Surface, c *uv.Cell, to, alt color.Color, k float64) {
	if rgba(s.Fg(c)) == rgba(to) {
		to = alt
	}
	c.Style.Fg = offPalette(s.Mix(s.Fg(c), to, k))
}

// borderCornerSpan is how far cell x, y on the edge of a w by h box is from
// its nearest corner along its side, as a share of half that side, from 0 at
// a corner to nearly 1 in the middle. Each cell is measured from its middle,
// so a short side, such as one row between two corners, does not wait until
// the end.
func borderCornerSpan(w, h, x, y int) float64 {
	along, side := x, w
	if y > 0 && y < h-1 {
		along, side = y, h
	}
	half := float64(side-1) / 2
	if half <= 0 {
		return 0
	}
	return max(float64(min(along, side-1-along))-0.5, 0) / half
}

// borderCorners shows a box's four corners first, then each side from both
// its corners in to its middle as Grow goes from 0 to 1, and fades in what is
// inside it by Inside.
type borderCorners struct{ Grow, Inside float64 }

// Apply implements fx.Effect.
func (e borderCorners) Apply(s *canvas.Surface, _ float64) {
	if e.Grow < 1 {
		w, h := s.Width(), s.Height()
		borderWalk(w, h, func(x, y, _, _ int) {
			if borderCornerSpan(w, h, x, y) > e.Grow {
				s.Hide(x, y)
			}
		})
	}
	borderFadeInside(s, e.Inside)
}

// borderCornerTips lights the growing ends of each side, where they are
// drawn in, in Color, or in Alt on an edge already in Color.
type borderCornerTips struct {
	Grow       float64
	Color, Alt color.Color
}

// Apply implements fx.Effect.
func (e borderCornerTips) Apply(s *canvas.Surface, _ float64) {
	if e.Grow >= 1 {
		return
	}
	w, h := s.Width(), s.Height()
	borderWalk(w, h, func(x, y, _, _ int) {
		if !s.Visible(x, y) {
			return
		}
		k := 1 - (e.Grow-borderCornerSpan(w, h, x, y))*4
		if k <= 0 || k > 1 {
			return
		}
		borderLight(s, s.Cell(x, y), e.Color, e.Alt, k)
	})
}
