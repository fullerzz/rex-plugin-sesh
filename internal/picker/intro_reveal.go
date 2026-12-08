package picker

import (
	"image"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/canvas"
	"bloomfx.dev/bloom/fx"
)

// revealIntros are whole-screen entrances: bloom's transition effects run
// over the entire picker through the screen hook.
var revealIntros = []intro{
	{
		// Inset, the band opens with the filter's top border and the
		// footer as its edges, like a CRT turning on.
		name:     "reveal-unfold",
		about:    "splits open from the middle like a CRT",
		duration: 240 * time.Millisecond,
		screen:   revealScreen(anim.OutCubic, revealInset{Effect: fx.Unfold{}}),
	},
	{
		// A soft-edged wipe: each row fades in a little after the one
		// above it, as a menu drops down.
		name:     "reveal-cascade",
		about:    "rows fade in from the top, one after another",
		duration: 280 * time.Millisecond,
		screen:   revealScreen(anim.OutQuad, fx.Stagger{Effect: revealFadeIn{}, From: fx.Top, Spread: 0.6}),
	},
}

// revealFadeIn fades a node in from the terminal's background. It runs
// fx.Fade over its second half only: the picker draws no backgrounds, so
// over its first half fx.Fade shows nothing but the blank screen beneath,
// which reads as a delay. Blended colors are kept off the palette's, so the
// preview's ANSI colors are drawn in the theme's once it ends.
type revealFadeIn struct{}

// Apply implements fx.Effect.
func (revealFadeIn) Apply(s *canvas.Surface, t float64) {
	if t >= 1 {
		return
	}
	if t > 0 {
		t = 0.5 + t/2
	}
	paletteDistinct{Effect: fx.Fade{}}.Apply(s, t)
}

// revealInset runs Effect on the picker without the blank row above it and
// the one below, so an effect that draws a node's first and last rows from
// the start, as fx.Unfold does, leads with the filter's border and the
// footer rather than with blank rows. The blank rows are left as they are.
type revealInset struct{ Effect fx.Effect }

// Apply implements fx.Effect.
func (e revealInset) Apply(s *canvas.Surface, t float64) {
	if s.Height() <= 2 {
		e.Effect.Apply(s, t)
		return
	}
	e.Effect.Apply(s.Sub(image.Rect(0, 1, s.Width(), s.Height()-1)), t)
}

// revealScreen runs effects over the whole picker with the progress eased.
func revealScreen(ease anim.Easing, effects ...fx.Effect) func(introContext, bloom.Child) bloom.Child {
	return func(c introContext, picker bloom.Child) bloom.Child {
		if c.t >= 1 {
			return picker
		}
		return bloom.Transition(ease(c.t), picker, effects...)
	}
}
