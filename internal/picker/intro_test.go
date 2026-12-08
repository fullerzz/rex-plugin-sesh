package picker

import (
	"fmt"
	"image/color"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fullerzz/rex-plugin-sesh/internal/config"
	"github.com/fullerzz/rex-plugin-sesh/internal/model"
)

// introModel is a picker with enough on screen to judge an intro by.
func introModel(t *testing.T, width, height int) teaModel {
	t.Helper()
	items := []model.Session{
		{Name: "rex-plugin-sesh", Source: "rex", SessionID: "w1", Path: "~/Code/Go/rex-plugin-sesh", AgentStatus: "working"},
		{Name: "dotfiles", Source: "rex", SessionID: "w2", Path: "~/.dotfiles"},
		{Name: "bloom", Source: "rex", SessionID: "w3", Path: "~/Code/Go/bloom", AgentStatus: "idle"},
		{Name: "homelab", Source: "config", Path: "~/Code/Infra/homelab"},
		{Name: "notes", Source: "config", Path: "~/Documents/notes"},
		{Name: "api-gateway", Source: "zoxide", Path: "~/Code/Work/api-gateway"},
		{Name: "web-dashboard", Source: "zoxide", Path: "~/Code/Work/web-dashboard"},
		{Name: "infra-terraform", Source: "zoxide", Path: "~/Code/Work/infra-terraform"},
		{Name: "advent-of-code", Source: "zoxide", Path: "~/Code/Misc/advent-of-code"},
		{Name: "scratch", Source: "zoxide", Path: "~/tmp/scratch"},
	}
	m := newTeaModel(items, Options{DisplayOptions: DisplayOptions{ShowIcons: true}})
	t.Cleanup(func() { m.cancelActivePreview() })
	m.width, m.height, m.reduceMotion = width, height, false
	lines := []string{
		"\x1b[1;34mcmd\x1b[0m       \x1b[1;34mdocs\x1b[0m      \x1b[1;34minternal\x1b[0m  \x1b[1;34mtestdata\x1b[0m",
		"AGENTS.md go.mod    justfile  README.md",
		"",
		"\x1b[33m* bloom-animations\x1b[0m 0c4cbc0 feat: make the picker settings key configurable",
		"  main             2c2ac8c feat: rank open sessions above zoxide entries",
		"",
		"\x1b[32mM\x1b[0m internal/picker/layout.go",
		"\x1b[32mM\x1b[0m internal/picker/tea.go",
		"\x1b[31m?\x1b[0m internal/picker/intro.go",
	}
	m.preview = strings.Join(lines, "\n")
	return m
}

// introAt holds m's intro at progress at.
func introAt(m teaModel, playing intro, at float64) teaModel {
	m.intro = introState{playing: &playing, hold: &at}
	return m
}

// The config validates picker.intro against its own list, which the settings
// editor also offers.
func TestConfigListsEveryIntro(t *testing.T) {
	all := allIntros()
	names := make([]string, len(all))
	for i, candidate := range all {
		names[i] = candidate.name
	}
	assert.Equal(t, config.IntroNames(), names)
	assert.NotNil(t, introNamed(config.DefaultIntro))
	assert.Nil(t, introNamed(config.IntroNone))
	assert.Nil(t, introNamed(""))
}

func TestIntroNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, candidate := range allIntros() {
		assert.NotEmpty(t, candidate.name)
		assert.NotEmpty(t, candidate.about, candidate.name)
		assert.NotEqual(t, config.IntroNone, candidate.name)
		assert.Positive(t, candidate.duration, candidate.name)
		assert.LessOrEqual(t, candidate.duration, 1500*time.Millisecond, candidate.name)
		assert.False(t, seen[candidate.name], "duplicate intro %q", candidate.name)
		seen[candidate.name] = true
	}
}

// An intro ends on the picker as it is drawn without one, so nothing jumps
// when it stops playing, in a wide pane, a stacked one, and a short one.
func TestIntrosEndOnThePicker(t *testing.T) {
	for _, size := range [][2]int{{120, 30}, {60, 24}, {80, 6}} {
		plain := introModel(t, size[0], size[1])
		want := plain.View().Content
		for _, candidate := range allIntros() {
			t.Run(fmt.Sprintf("%s %dx%d", candidate.name, size[0], size[1]), func(t *testing.T) {
				for _, at := range []float64{0, 0.13, 0.5, 0.87} {
					frame := introAt(introModel(t, size[0], size[1]), candidate, at).View().Content
					lines := strings.Split(frame, "\n")
					require.Len(t, lines, size[1], "at %v", at)
					for _, line := range lines {
						require.LessOrEqual(t, ansi.StringWidth(line), size[0], "at %v", at)
					}
				}
				assert.Equal(t, want, introAt(introModel(t, size[0], size[1]), candidate, 1).View().Content)
			})
		}
	}
}

// A key typed while the intro plays ends it and still reaches the filter.
func TestKeyEndsTheIntro(t *testing.T) {
	all := allIntros()
	if len(all) == 0 {
		t.Skip("no intros")
	}
	m := introModel(t, 120, 30)
	m.intro = introState{playing: &all[0], pending: true}
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = updated.(teaModel)
	require.True(t, m.intro.pending, "the intro waits for the terminal's background")
	updated, _ = m.Update(tea.BackgroundColorMsg{Color: color.Black})
	m = updated.(teaModel)
	require.True(t, m.intro.progress.Animating())

	updated, _ = m.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	m = updated.(teaModel)
	assert.False(t, m.intro.progress.Animating())
	assert.Equal(t, "a", m.input.Value())
	_, playing := m.introContext()
	assert.Nil(t, playing)
}

// A terminal that never reports its background does not hold the intro up.
func TestIntroStartsWithoutTerminalColors(t *testing.T) {
	all := allIntros()
	if len(all) == 0 {
		t.Skip("no intros")
	}
	m := introModel(t, 120, 30)
	m.intro = introState{playing: &all[0], pending: true}
	updated, cmd := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = updated.(teaModel)
	require.NotNil(t, cmd)
	updated, _ = m.Update(introColorWaitMsg{})
	m = updated.(teaModel)
	assert.True(t, m.intro.progress.Animating())
}

// reveal-unfold draws the footer over the list's rows as it opens, and a
// click there must not choose the session whose row rests under it.
func TestMouseIgnoredWhileIntroPlays(t *testing.T) {
	click := tea.MouseClickMsg{X: 20, Y: listFirstRowIndex, Button: tea.MouseLeft}
	plain := introModel(t, 120, 30)
	require.NotNil(t, plain.View().OnMouse)
	require.NotNil(t, plain.View().OnMouse(click), "the click lands on a row once the intro is over")

	// bloom runs a click's handlers once, so a fresh picker takes this one.
	plain = introModel(t, 120, 30)
	plain.View()
	_, cmd := plain.Update(click)
	require.NotNil(t, cmd, "the click reaches the row through Update once the intro is over")
	require.Equal(t, workspaceClickedMsg{key: model.Key(plain.list.Filtered[0])}, previewResult(cmd))

	wheel := tea.MouseWheelMsg{X: 20, Y: listFirstRowIndex, Button: tea.MouseWheelDown}
	for _, candidate := range allIntros() {
		for _, at := range []float64{0, 0.5} {
			m := introAt(introModel(t, 120, 30), candidate, at)
			assert.Nil(t, m.View().OnMouse, "%s at %v", candidate.name, at)
			// Bubble Tea sends every mouse event to Update as well, and
			// bloom routes one OnMouse did not see against the last frame.
			_, cmd := m.Update(click)
			assert.Nil(t, cmd, "click: %s at %v", candidate.name, at)
			updated, cmd := m.Update(wheel)
			assert.Nil(t, cmd, "wheel: %s at %v", candidate.name, at)
			after := updated.(teaModel)
			assert.Equal(t, m.list.Selected, after.list.Selected, "wheel: %s at %v", candidate.name, at)
			assert.Equal(t, m.listFocused, after.listFocused, "wheel: %s at %v", candidate.name, at)
		}
	}
}

// A paste as the picker opens ends the intro, as a key does, so the rows
// it filters to show at once.
func TestPasteEndsTheIntro(t *testing.T) {
	all := allIntros()
	if len(all) == 0 {
		t.Skip("no intros")
	}
	m := introModel(t, 120, 30)
	m.intro = introState{playing: &all[0], pending: true}
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = updated.(teaModel)
	updated, _ = m.Update(tea.BackgroundColorMsg{Color: color.Black})
	m = updated.(teaModel)
	require.True(t, m.intro.progress.Animating())

	updated, _ = m.Update(tea.PasteMsg{Content: "dotfiles"})
	m = updated.(teaModel)
	assert.False(t, m.intro.progress.Animating())
	assert.Equal(t, "dotfiles", m.input.Value())
	_, playing := m.introContext()
	assert.Nil(t, playing)
}

// Until the terminal reports its background, an intro that blends toward it
// would blend toward black, which shows on a light terminal. The picker
// stays blank while it waits, and plays from the reported color.
func TestIntroBlankUntilTerminalColors(t *testing.T) {
	light := color.RGBA{R: 0xfa, G: 0xfa, B: 0xfa, A: 0xff}
	for _, candidate := range allIntros() {
		t.Run(candidate.name, func(t *testing.T) {
			m := introModel(t, 120, 30)
			m.intro = introState{playing: &candidate, pending: true}
			updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
			m = updated.(teaModel)
			require.True(t, m.intro.pending)
			frame := m.View().Content
			assert.Empty(t, strings.TrimSpace(ansi.Strip(frame)), "nothing is drawn while the intro waits")
			assert.NotContains(t, frame, "38;2;", "no color is drawn while the intro waits")

			updated, _ = m.Update(tea.BackgroundColorMsg{Color: light})
			m = updated.(teaModel)
			require.False(t, m.intro.pending)
			require.True(t, m.intro.progress.Animating())
			assert.NotContains(t, m.View().Content, "38;2;0;0;1m", "the first frame blends toward the light background")
		})
	}
}

// The timer that stops the wait for the terminal's background is not picker
// input: a late one must not refilter the list or restart the preview.
func TestLateIntroColorWaitIsDropped(t *testing.T) {
	m := introModel(t, 120, 30)
	m.intro = introState{}
	// A refilter would list every session again.
	m.list.Filtered = m.list.Filtered[:1]
	updated, cmd := m.Update(introColorWaitMsg{})
	m = updated.(teaModel)
	assert.Nil(t, cmd)
	assert.Len(t, m.list.Filtered, 1)
}

// TestIntroStoryboard prints an intro's frames as plain text, to judge it
// without a terminal:
//
//	INTRO_STORYBOARD=name go test ./internal/picker -run TestIntroStoryboard -v
//
// INTRO_STORYBOARD=all prints every intro. INTRO_SIZE=100x28 sets the
// screen, INTRO_STEPS=8 the number of frames, and INTRO_ANSI=1 keeps the
// colors as escape sequences.
func TestIntroStoryboard(t *testing.T) {
	want := os.Getenv("INTRO_STORYBOARD")
	if want == "" {
		t.Skip("set INTRO_STORYBOARD to an intro's name, or all")
	}
	width, height := 100, 28
	if size := os.Getenv("INTRO_SIZE"); size != "" {
		_, err := fmt.Sscanf(size, "%dx%d", &width, &height)
		require.NoError(t, err)
	}
	steps := 8
	if value := os.Getenv("INTRO_STEPS"); value != "" {
		parsed, err := strconv.Atoi(value)
		require.NoError(t, err)
		steps = parsed
	}
	found := false
	for _, candidate := range allIntros() {
		if want != "all" && want != candidate.name {
			continue
		}
		found = true
		fmt.Printf("\n######## %s (%s): %s\n", candidate.name, candidate.duration, candidate.about)
		for step := range steps + 1 {
			at := float64(step) / float64(steps)
			frame := introAt(introModel(t, width, height), candidate, at).View().Content
			if os.Getenv("INTRO_ANSI") == "" {
				frame = ansi.Strip(frame)
			}
			fmt.Printf("---- %s t=%.2f (%s)\n%s\n", candidate.name, at, time.Duration(at*float64(candidate.duration)).Round(time.Millisecond), frame)
		}
	}
	require.True(t, found, "no intro named %q; have %v", want, config.IntroNames())
}
