package picker

import (
	"image"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/canvas"
	"bloomfx.dev/bloom/fx"
	uv "github.com/charmbracelet/ultraviolet"
)

// glyphSeed keeps the random effects on the same pattern every time the
// picker opens, so an intro looks the same each time.
const glyphSeed = 7

// glyphIntros resolve the picker's text in place with bloom's glyph effects.
var glyphIntros = []intro{
	{
		name:     "glyph-decode",
		about:    "frames fade in, each line decodes from the left",
		duration: 320 * time.Millisecond,
		part: glyphParts(func(part introPart) glyphThen {
			return glyphThen{
				First: glyphInside{Effect: glyphTextOnly{fx.Decode{From: bloom.Left, Seed: glyphSeed + uint32(part)}}},
				Then:  fx.Delay{Effect: fx.Fade{}, To: 0.35},
			}
		}),
	},
	{
		name:     "glyph-shade",
		about:    "the picker dithers in from the top, ░ ▒ ▓",
		duration: 280 * time.Millisecond,
		screen: func(c introContext, picker bloom.Child) bloom.Child {
			if c.t >= 1 {
				return picker
			}
			return bloom.Transition(c.t, picker, paletteDistinct{Effect: fx.Stagger{Effect: fx.Shade{Seed: glyphSeed}, From: bloom.Top, Spread: 0.75}})
		},
	},
	{
		name:     "glyph-compose",
		about:    "filter types, list decodes, preview shades in",
		duration: 400 * time.Millisecond,
		part: glyphParts(func(part introPart) glyphThen {
			var inside fx.Effect
			switch part {
			case introFilter:
				inside = fx.Delay{Effect: fx.Typewriter{}, To: 0.5}
			case introList:
				inside = fx.Delay{Effect: glyphTextOnly{fx.Decode{From: bloom.Left, Seed: glyphSeed}}, From: 0.1, To: 0.8}
			case introPreview:
				inside = fx.Delay{Effect: fx.Stagger{Effect: fx.Shade{Seed: glyphSeed}, From: bloom.Top, Spread: 0.6}, From: 0.25}
			default:
				inside = fx.Delay{Effect: fx.Typewriter{}, From: 0.4}
			}
			return glyphThen{First: glyphInside{Effect: inside}, Then: fx.Delay{Effect: fx.Fade{}, To: 0.3}}
		}),
	},
}

// glyphParts draws every part of the picker through the effects made for
// it, usually a glyph effect and then a fade, with the progress eased out so
// the text lands softly.
func glyphParts(effects func(part introPart) glyphThen) func(introContext, introPart, bloom.Child) bloom.Child {
	return func(c introContext, part introPart, node bloom.Child) bloom.Child {
		if c.t >= 1 {
			return node
		}
		return bloom.Transition(anim.OutQuad(c.t), node, paletteDistinct{Effect: effects(part)})
	}
}

// glyphThen runs First and then Then, as a transition runs a list of
// effects, so two can stand where one effect is wanted. It is a struct, not
// a slice, as bloom compares effects with ==.
type glyphThen struct{ First, Then fx.Effect }

// Apply implements fx.Effect.
func (e glyphThen) Apply(s *canvas.Surface, t float64) {
	e.First.Apply(s, t)
	if e.Then != nil {
		e.Then.Apply(s, t)
	}
}

// glyphInside runs Effect on a panel's inside only, so its frame, and the
// titles on it, hold still while the text within resolves. A node too small
// to have an inside, such as the footer, gets the effect whole.
type glyphInside struct{ Effect fx.Effect }

// Apply implements fx.Effect.
func (e glyphInside) Apply(s *canvas.Surface, t float64) {
	w, h := s.Width(), s.Height()
	if w < 3 || h < 3 {
		e.Effect.Apply(s, t)
		return
	}
	e.Effect.Apply(s.Sub(image.Rect(1, 1, w-1, h-1)), t)
}

// glyphTextOnly runs Effect and then blanks again any blank cell it drew a
// glyph into, so an effect like fx.Decode resolves the text alone and leaves
// the empty rows and the space after each line quiet.
type glyphTextOnly struct{ Effect fx.Effect }

// Apply implements fx.Effect.
func (e glyphTextOnly) Apply(s *canvas.Surface, t float64) {
	if t >= 1 {
		e.Effect.Apply(s, t)
		return
	}
	var blanks []image.Point
	for at, c := range s.Cells() {
		if c.Content == " " {
			blanks = append(blanks, at)
		}
	}
	e.Effect.Apply(s, t)
	for _, at := range blanks {
		if !s.Visible(at.X, at.Y) {
			continue
		}
		if c := s.Cell(at.X, at.Y); c.Content != " " {
			c.Content = " "
			c.Style.Attrs &^= uv.AttrBold
		}
	}
}
