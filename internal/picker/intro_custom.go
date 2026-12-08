package picker

import (
	"image"
	"image/color"
	"math"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/canvas"
	uv "github.com/charmbracelet/ultraviolet"
)

// customIntros are hand-written effects that work with color and light: the
// picker's cells keep their glyphs and are drawn in other colors, or with a
// glow behind them, until they settle into their own.
var customIntros = []intro{
	{
		name:     "custom-bloom",
		about:    "true color blooms out from the filter line",
		duration: 420 * time.Millisecond,
		screen: func(c introContext, picker bloom.Child) bloom.Child {
			if c.t >= 1 {
				return picker
			}
			return bloom.Transition(c.t, picker, customBloom{
				At:   customFilterLine(c),
				Tint: skyColor,
			})
		},
	},
	{
		name:     "custom-rim",
		about:    "a lit edge sweeps in and cools behind it",
		duration: 360 * time.Millisecond,
		screen: func(c introContext, picker bloom.Child) bloom.Child {
			if c.t >= 1 {
				return picker
			}
			return bloom.Transition(anim.OutQuad(c.t), picker, customRim{Tint: skyColor})
		},
	},
	{
		name:     "custom-haze",
		about:    "a soft glow of the picker sharpens into text",
		duration: 380 * time.Millisecond,
		screen: func(c introContext, picker bloom.Child) bloom.Child {
			if c.t >= 1 {
				return picker
			}
			return bloom.Transition(anim.OutQuad(c.t), picker, customHaze{})
		},
	},
}

// customFilterLine is where the filter's text is on screen: the row below
// the filter box's top border, in the middle.
func customFilterLine(c introContext) image.Point {
	return image.Pt(c.width/2, 2)
}

// customPalette draws a cell in a palette color for progress p, where 1 is
// the cell as it is, and reports whether the cell was one. Palette colors
// are never blended (see effects.go): the cell is hidden for the first half
// and faint for the second.
func customPalette(s *canvas.Surface, at image.Point, c *uv.Cell, p float64) bool {
	if !isPalette(c.Style.Fg) && !isPalette(c.Style.Bg) {
		return false
	}
	switch {
	case p < 0.5:
		s.Hide(at.X, at.Y)
	case p < 1:
		c.Style.Attrs |= uv.AttrFaint
	}
	return true
}

// customContrast is how far a color stands out from the terminal's
// background, from 0 to 1.
func customContrast(s *canvas.Surface, c color.Color) float64 {
	a, b := rgba(c), rgba(s.Env.Bg)
	luma := func(v color.RGBA) float64 {
		return 0.299*float64(v.R) + 0.587*float64(v.G) + 0.114*float64(v.B)
	}
	return math.Abs(luma(a)-luma(b)) / 255
}

func customClamp(v float64) float64 { return min(max(v, 0), 1) }

func customSmooth(k float64) float64 {
	k = customClamp(k)
	return k * k * (3 - 2*k)
}

// customBloom draws every cell in Tint, as bright as the cell's own color
// stands out, and lets the cells' own colors spread out from At in a soft
// circle, rows counting double so it looks round.
type customBloom struct {
	// At is where the color starts, in the surface's coordinates.
	At image.Point
	// Tint is the color cells are drawn in before their own reaches them.
	Tint color.Color
}

// customBloomSoft is how wide the circle's edge is, as a part of the way
// from At to the farthest corner.
const customBloomSoft = 0.5

// Apply implements fx.Effect.
func (e customBloom) Apply(s *canvas.Surface, t float64) {
	if t >= 1 {
		return
	}
	cx, cy := float64(e.At.X)+0.5, float64(e.At.Y)+0.5
	w, h := float64(s.Width()), float64(s.Height())
	far := math.Hypot(max(cx, w-cx), 2*max(cy, h-cy))
	front := t * (1 + customBloomSoft)
	// The tinted picker itself comes up from the background quickly.
	shown := customSmooth(t / 0.25)
	for at, c := range s.Cells() {
		d := math.Hypot(float64(at.X)+0.5-cx, 2*(float64(at.Y)+0.5-cy)) / far
		p := customClamp((front - d) / customBloomSoft)
		if p >= 1 || customPalette(s, at, c, p) {
			continue
		}
		k := customSmooth(p)
		fg := s.Fg(c)
		ghost := s.Mix(s.Env.Bg, e.Tint, shown*(0.2+0.6*customContrast(s, fg)))
		c.Style.Fg = offPalette(s.Mix(ghost, fg, k))
		if c.Style.Bg != nil {
			c.Style.Bg = offPalette(s.Mix(s.Env.Bg, c.Style.Bg, k*shown))
		}
	}
}

// customRim reveals the picker from its top left corner with a front whose
// edge is lit in Tint: the cells just behind it glow, and cool to their own
// colors the farther behind they are.
type customRim struct {
	Tint color.Color
}

// Apply implements fx.Effect.
func (e customRim) Apply(s *canvas.Surface, t float64) {
	if t >= 1 {
		return
	}
	// Measured in columns, a row counting as two, so the front runs at 45
	// degrees as the terminal draws it.
	extent := float64(s.Width() + 2*s.Height())
	wake := max(10, extent*0.18)
	front := t * (extent + wake)
	glow := s.Mix(e.Tint, s.Env.Fg, 0.45)
	for at, c := range s.Cells() {
		behind := front - float64(at.X+2*at.Y)
		if behind < 0 {
			s.Hide(at.X, at.Y)
			continue
		}
		p := behind / wake
		if p >= 1 || customPalette(s, at, c, p) {
			continue
		}
		k := 1 - p
		c.Style.Fg = offPalette(s.Mix(s.Fg(c), glow, 0.9*k*k))
		if edge := 1 - behind/3; edge > 0 {
			c.Style.Bg = offPalette(s.Mix(s.Bg(c), e.Tint, 0.3*edge))
		}
	}
}

// customHaze starts the picker out of focus: each glyph's color is spread
// as a soft glow over the cells around it, and the glyphs themselves are
// faint on it. The glow fades as the glyphs sharpen.
type customHaze struct{}

// customHazeX and customHazeY are how far a glyph's glow reaches, in columns
// and rows.
const customHazeX, customHazeY = 3, 1

// Apply implements fx.Effect.
func (customHaze) Apply(s *canvas.Surface, t float64) {
	if t >= 1 {
		return
	}
	w, h := s.Width(), s.Height()
	// A summed-area table of the glyphs' colors, and of how many there are,
	// so each cell's glow is the average of a box around it.
	stride := w + 1
	sum := make([][4]float64, stride*(h+1))
	for y := range h {
		for x := range w {
			var v [4]float64
			if c := s.Cell(x, y); c != nil && s.Visible(x, y) && c.Width > 0 && c.Content != " " && c.Content != "" && !isPalette(c.Style.Fg) {
				ink := rgba(s.Fg(c))
				v = [4]float64{float64(ink.R), float64(ink.G), float64(ink.B), 1}
			}
			i := (y+1)*stride + x + 1
			for k := range v {
				sum[i][k] = v[k] + sum[i-1][k] + sum[i-stride][k] - sum[i-stride-1][k]
			}
		}
	}
	box := func(x, y int) [4]float64 {
		x0, y0 := max(x-customHazeX, 0), max(y-customHazeY, 0)
		x1, y1 := min(x+customHazeX+1, w), min(y+customHazeY+1, h)
		var v [4]float64
		for k := range v {
			v[k] = sum[y1*stride+x1][k] - sum[y0*stride+x1][k] - sum[y1*stride+x0][k] + sum[y0*stride+x0][k]
		}
		return v
	}
	area := float64((2*customHazeX + 1) * (2*customHazeY + 1))
	// The haze comes up from the background at first, and the glyphs come
	// out of it.
	shown := customSmooth(t / 0.2)
	glow := 0.45 * shown * (1 - customSmooth(t/0.85))
	sharp := 0.25 + 0.75*customSmooth(t)
	for at, c := range s.Cells() {
		if isPalette(c.Style.Bg) || c.Width != 1 && isPalette(c.Style.Fg) {
			customPalette(s, at, c, t)
			continue
		}
		palette := isPalette(c.Style.Fg)
		if palette && t < 0.5 {
			// Blank, so the haze still covers it.
			c.Content, c.Style.Fg = " ", nil
		}
		if t < 0.7 {
			c.Style.Attrs &^= uv.AttrBold
		}
		bg := s.Bg(c)
		if v := box(at.X, at.Y); v[3] > 0 && glow > 0.01 {
			ink := color.RGBA{R: uint8(v[0] / v[3]), G: uint8(v[1] / v[3]), B: uint8(v[2] / v[3]), A: 0xff}
			bg = s.Mix(bg, ink, glow*min(1, 2*v[3]/area))
			c.Style.Bg = offPalette(bg)
		}
		switch {
		case palette:
			c.Style.Attrs |= uv.AttrFaint
		default:
			c.Style.Fg = offPalette(s.Mix(bg, s.Fg(c), sharp*shown))
		}
	}
}
