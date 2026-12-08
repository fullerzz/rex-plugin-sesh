package picker

import (
	"fmt"
	"os"
	"strings"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/canvas"
	tea "charm.land/bubbletea/v2"
)

// intro is a launch animation: how the picker draws itself while its
// progress runs from 0 to 1 after it opens. Every hook is optional, and at
// progress 1 a hook must leave what it is given as it is, so the picker
// does not jump when the intro ends.
type intro struct {
	name     string
	about    string
	duration time.Duration
	// screen wraps the whole picker.
	screen func(c introContext, picker bloom.Child) bloom.Child
	// box changes a panel's box before part wraps it, such as its border.
	// The footer has no box.
	box func(c introContext, part introPart, box bloom.BoxNode) bloom.BoxNode
	// part wraps one part of the picker.
	part func(c introContext, part introPart, node bloom.Child) bloom.Child
}

// introContext is what an intro's hooks draw from.
type introContext struct {
	// t is the progress, from 0 to 1, linear in time.
	t float64
	// width and height are the screen's.
	width, height int
}

// introPart names the parts of the picker an intro can draw differently.
type introPart int

const (
	introFilter introPart = iota
	introList
	introPreview
	introFooter
)

// introFamilies holds every intro, a file to a family.
func introFamilies() [][]intro {
	return [][]intro{revealIntros, glyphIntros, borderIntros, customIntros, motionIntros}
}

func allIntros() []intro {
	var all []intro
	for _, family := range introFamilies() {
		all = append(all, family...)
	}
	return all
}

// introNamed finds an intro by name. An empty name, as tests leave it, and
// config.IntroNone play nothing.
func introNamed(name string) *intro {
	for _, candidate := range allIntros() {
		if candidate.name == name {
			return &candidate
		}
	}
	return nil
}

// introLabSlowdown is how much longer an intro runs in the lab's slow motion.
const introLabSlowdown = 5

// introState is the picker's launch animation.
type introState struct {
	// playing is the intro to play, or nil.
	playing *intro
	// pending holds the first frame at progress 0 until the intro starts:
	// once the screen's size and the terminal's background are known. An
	// effect that blends toward the background would flash the wrong color
	// if it ran before the terminal answered.
	pending bool
	sized   bool
	colored bool
	// progress is at rest at 1 until the intro plays from 0.
	progress anim.Value
	// lab cycles through every intro with the function keys, to compare them.
	lab  bool
	slow bool
	// hold draws the intro at a fixed progress, for storyboards and tests.
	hold *float64
}

func newIntroState(name string, reduceMotion bool) introState {
	value := os.Getenv("REX_SESH_INTRO_LAB")
	state := introState{lab: value == "1" || strings.EqualFold(value, "true")}
	if reduceMotion {
		return introState{}
	}
	state.playing = introNamed(name)
	if state.lab && state.playing == nil {
		if all := allIntros(); len(all) > 0 {
			state.playing = &all[0]
		}
	}
	state.pending = state.playing != nil
	return state
}

// context is the intro and what it draws from, or nil when none is playing.
func (s introState) context(width, height int) (introContext, *intro) {
	if s.playing == nil {
		return introContext{}, nil
	}
	c := introContext{width: width, height: height}
	switch {
	case s.hold != nil:
		c.t = *s.hold
	case s.pending:
	case s.progress.Animating():
		c.t = s.progress.Float()
	default:
		return introContext{}, nil
	}
	return c, s.playing
}

// introColorWait is how long a pending intro waits for the terminal to
// report its background before it starts without it.
const introColorWait = 80 * time.Millisecond

type introColorWaitMsg struct{}

// ready starts a pending intro once msg completes what it waits for.
func (s introState) ready(msg tea.Msg) (introState, tea.Cmd) {
	if !s.pending {
		return s, nil
	}
	var wait tea.Cmd
	switch msg.(type) {
	case tea.WindowSizeMsg:
		if !s.sized && !s.colored {
			wait = tea.Tick(introColorWait, func(time.Time) tea.Msg { return introColorWaitMsg{} })
		}
		s.sized = true
	case tea.BackgroundColorMsg, introColorWaitMsg:
		s.colored = true
	}
	if !s.sized || !s.colored {
		return s, wait
	}
	return s.start()
}

// waiting reports whether a pending intro still waits to start. Until the
// terminal reports its background, an effect that blends toward it blends
// toward black, so the picker stays blank instead.
func (s introState) waiting() bool {
	return s.playing != nil && s.pending && s.hold == nil
}

// introBlank hides every cell, so the terminal's own background shows.
type introBlank struct{}

// Apply implements fx.Effect.
func (introBlank) Apply(s *canvas.Surface, _ float64) {
	for y := range s.Height() {
		for x := range s.Width() {
			s.Hide(x, y)
		}
	}
}

// start plays the intro from its first frame.
func (s introState) start() (introState, tea.Cmd) {
	if s.playing == nil {
		return s, nil
	}
	duration := s.playing.duration
	if s.slow {
		duration *= introLabSlowdown
	}
	s.pending = false
	s.progress = anim.NewValue(1, anim.Duration(duration), anim.Ease(anim.Linear))
	return s, s.progress.Play(0, 1)
}

// finish ends a playing intro at once, so a key typed as the picker opens
// is never held up by it.
func (s introState) finish() introState {
	s.pending = false
	s.progress.Set(1)
	return s
}

// labKey handles the lab's keys: replay, next, previous, and slow motion.
func (s introState) labKey(key string) (introState, tea.Cmd, bool) {
	if !s.lab {
		return s, nil, false
	}
	all := allIntros()
	if len(all) == 0 {
		return s, nil, false
	}
	step := 0
	switch key {
	case "f5":
	case "f6":
		step = 1
	case "f7":
		step = -1
	case "f8":
		s.slow = !s.slow
	default:
		return s, nil, false
	}
	at := 0
	for i, candidate := range all {
		if s.playing != nil && candidate.name == s.playing.name {
			at = i
		}
	}
	at = (at + step + len(all)) % len(all)
	s.playing = &all[at]
	s, cmd := s.start()
	return s, cmd, true
}

// labText is the lab's footer: the intro on screen and the keys.
func (s introState) labText() string {
	all := allIntros()
	if s.playing == nil {
		return "intro lab: no intros"
	}
	at := 0
	for i, candidate := range all {
		if candidate.name == s.playing.name {
			at = i
		}
	}
	speed := ""
	if s.slow {
		speed = " slow"
	}
	return fmt.Sprintf("[%d/%d%s] %s · f5 replay · f6 next · f7 prev · f8 slow · %s", at+1, len(all), speed, s.playing.name, s.playing.about)
}

// introContext is the playing intro and what it draws from, or nil.
func (m teaModel) introContext() (introContext, *intro) {
	return m.intro.context(m.contentWidth()+horizontalPadding*2, m.windowHeight())
}

// introScreen draws the whole picker through the playing intro.
//
//nolint:ireturn // An intro may draw the picker through a transition.
func (m teaModel) introScreen(picker bloom.Child) bloom.Child {
	if m.intro.waiting() {
		return bloom.Transition(0, picker, introBlank{})
	}
	if c, playing := m.introContext(); playing != nil && playing.screen != nil {
		return playing.screen(c, picker)
	}
	return picker
}

// introBox draws a panel's box through the playing intro.
//
//nolint:ireturn // An intro may draw the box through a transition.
func (m teaModel) introBox(part introPart, box bloom.BoxNode) bloom.Child {
	if c, playing := m.introContext(); playing != nil && playing.box != nil {
		box = playing.box(c, part, box)
	}
	return m.introPart(part, box)
}

// introPart draws one part of the picker through the playing intro.
//
//nolint:ireturn // An intro may draw the part through a transition.
func (m teaModel) introPart(part introPart, node bloom.Child) bloom.Child {
	if c, playing := m.introContext(); playing != nil && playing.part != nil {
		return playing.part(c, part, node)
	}
	return node
}

// introEntersPanels reports whether the playing intro draws the panels one
// by one and leaves the screen as a whole alone. The divider's grip between
// the panels belongs to none of them, and would stand alone on the screen
// before they arrive. An intro with a screen hook draws the grip itself.
func (m teaModel) introEntersPanels() bool {
	c, playing := m.introContext()
	return playing != nil && c.t < 1 && playing.screen == nil && (playing.part != nil || playing.box != nil)
}
