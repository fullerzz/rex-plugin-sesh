package settings

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"bloomfx.dev/bloom"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/fullerzz/rex-plugin-sesh/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func openSized(t *testing.T, body string) (Model, string) {
	t.Helper()
	m, path := openKeysEditor(t, body)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 90, Height: 28})
	return next.(Model), path
}

// click presses node id on the last drawn frame, then delivers what its
// handler sends, as the program would.
func click(t *testing.T, m Model, id bloom.ID) (Model, tea.Cmd) {
	t.Helper()
	m.View()
	cmd, ok := m.ui.Click(id)
	require.True(t, ok, "%s is on screen", id)
	require.NotNil(t, cmd)
	next, cmd := m.Update(cmd())
	return next.(Model), cmd
}

func TestClicksEditReviewAndSave(t *testing.T) {
	m, path := openSized(t, "version = 1\n[picker]\nshow_icons = false\n")
	m, _ = click(t, m, rowIDs.Sub("picker.show_icons"))
	assert.Equal(t, true, m.changes()["picker.show_icons"], "a click toggles a switch")

	m, _ = click(t, m, button{box: formButtons, key: keySave}.id())
	require.Equal(t, review, m.mode)
	assert.True(t, m.focus.Is(button{box: dialogButtonID, key: keyYes}.id()), "the review opens on its save button")

	m, save := click(t, m, button{box: dialogButtonID, key: keyYes}.id())
	require.Equal(t, saving, m.mode)
	require.NotNil(t, save)
	next, _ := m.Update(save())
	m = next.(Model)
	assert.Empty(t, m.changes())
	cfg, _, err := config.Load(config.LoadOptions{Path: path})
	require.NoError(t, err)
	assert.True(t, cfg.TUI.ShowIcons)
}

func TestDialogButtonsTakeArrowsAndEnter(t *testing.T) {
	m, path := openSized(t, "version = 1\n")
	m, _ = press(t, m, tea.KeyEnter, 0)
	m, _ = press(t, m, tea.KeyEscape, 0)
	require.Equal(t, discard, m.mode)
	assert.True(t, m.focus.Is(button{box: dialogButtonID, key: keyNo}.id()), "discarding starts on keep editing")

	m, _ = press(t, m, tea.KeyRight, 0)
	assert.True(t, m.focus.Is(button{box: dialogButtonID, key: keyYes}.id()))
	m, _ = press(t, m, tea.KeyLeft, 0)
	m, _ = press(t, m, tea.KeyEnter, 0)
	assert.Equal(t, form, m.mode, "enter presses the focused button")
	assert.Len(t, m.changes(), 1)

	data, err := os.ReadFile(path) //nolint:gosec // Test-owned temporary file.
	require.NoError(t, err)
	assert.Equal(t, "version = 1\n", string(data))
}

func TestClickOutsideDialogKeepsEditing(t *testing.T) {
	m, _ := openSized(t, "version = 1\n")
	m, _ = press(t, m, tea.KeyEnter, 0)
	m, _ = press(t, m, 's', tea.ModCtrl)
	require.Equal(t, review, m.mode)
	m.View()
	cmd := m.ui.ClickAt(0, 0)
	require.NotNil(t, cmd)
	next, _ := m.Update(cmd())
	assert.Equal(t, form, next.(Model).mode)
}

func TestClickSelectsListItem(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	require.NoError(t, os.WriteFile(path, []byte("version = 1\n[list]\nblacklist = [\"a\", \"b\"]\n"), 0600))
	m, err := Open(config.LoadOptions{Path: path}, nil)
	require.NoError(t, err)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 90, Height: 28})
	m = next.(Model)
	m, _ = click(t, m, rowIDs.Sub("list.blacklist"))
	require.Equal(t, array, m.mode)
	m, _ = click(t, m, itemIDs.Sub(1))
	assert.Equal(t, 1, m.listCursor)
	m, _ = click(t, m, button{box: listButtons, key: keyOf('d', 0)}.id())
	assert.Equal(t, []string{"a"}, m.list)
}

func TestEditorsPlaceTerminalCursorAfterText(t *testing.T) {
	for _, key := range []string{"picker.prompt", "naming.path_components"} {
		t.Run(key, func(t *testing.T) {
			m, _ := openSized(t, "version = 1\n")
			m = selectField(t, m, key)
			m, _ = press(t, m, tea.KeyEnter, 0)
			require.Equal(t, editing, m.mode)
			m.area.SetValue("ab")
			m.input.SetValue("12")
			own := m.area.Cursor()
			if key == "naming.path_components" {
				own = m.input.Cursor()
			}
			view := m.View()
			require.NotNil(t, view.Cursor, "the editor shows the real cursor")
			r, ok := m.ui.Frame().Rect(editorID)
			require.True(t, ok)
			assert.Equal(t, r.Min.X+own.X, view.Cursor.X, "the cursor sits where the editor puts it")
			assert.Equal(t, r.Min.Y+own.Y, view.Cursor.Y)
		})
	}
}

func TestMinimumSizeKeepsEveryButton(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	require.NoError(t, os.WriteFile(path, []byte("version = 1\n[list]\nblacklist = [\"a\"]\n"), 0600))
	m, err := Open(config.LoadOptions{Path: path}, nil)
	require.NoError(t, err)
	next, _ := m.Update(tea.WindowSizeMsg{Width: minWidth, Height: minHeight})
	m = next.(Model)
	shown := func(texts ...string) {
		t.Helper()
		view := ansi.Strip(m.View().Content)
		for _, text := range texts {
			assert.Contains(t, view, text)
		}
	}
	shown("Revert ctrl+r", "Review ctrl+s", "Close esc")
	m = selectField(t, m, "list.blacklist")
	m, _ = press(t, m, tea.KeyEnter, 0)
	shown("Add a", "Edit e", "Delete d", "Cancel esc", "Apply ctrl+s")
	m, _ = press(t, m, 'e', 0)
	shown("Blacklist patterns item", "Cancel esc", "Apply ctrl+s")
	m, _ = press(t, m, tea.KeyEscape, 0)
	m, _ = press(t, m, tea.KeyEscape, 0)
	m = selectField(t, m, "naming.path_components")
	m, _ = press(t, m, tea.KeyEnter, 0)
	shown("A whole number of at least 1.", "Cancel esc", "Apply ctrl+s")
}

func TestConfirmOverEditorKeepsItsKind(t *testing.T) {
	m, _ := openSized(t, "version = 1\n")
	m = selectField(t, m, "naming.path_components")
	m, _ = press(t, m, tea.KeyEnter, 0)
	m.View()
	editor, ok := m.ui.Frame().Rect(editorID)
	require.True(t, ok)
	m, _ = press(t, m, 'c', tea.ModCtrl)
	require.Equal(t, discard, m.mode)
	m.View()
	beneath, ok := m.ui.Frame().Rect(editorID)
	require.True(t, ok)
	assert.Equal(t, editor, beneath, "the number editor stays beneath the confirmation")
}

func TestViewAsksForMouse(t *testing.T) {
	m, _ := openSized(t, "version = 1\n")
	assert.NotEqual(t, tea.MouseModeNone, m.View().MouseMode)
}

func TestWheelMovesSelection(t *testing.T) {
	m, _ := openSized(t, "version = 1\n")
	view := m.View()
	r, ok := m.ui.Frame().Rect(listID)
	require.True(t, ok)
	cmd := view.OnMouse(tea.MouseWheelMsg{X: r.Min.X + 2, Y: r.Min.Y + 2, Button: tea.MouseWheelDown})
	require.NotNil(t, cmd)
	msg := cmd()
	for batch, ok := msg.(tea.BatchMsg); ok; batch, ok = msg.(tea.BatchMsg) {
		require.Len(t, batch, 1)
		msg = batch[0]()
	}
	next, _ := m.Update(msg)
	assert.Equal(t, 1, next.(Model).cursor, "the wheel down moves the selection down")
}

func TestButtonClickIgnoredOnceItsDialogCloses(t *testing.T) {
	m, path := openSized(t, "version = 1\n")
	m, _ = press(t, m, tea.KeyEnter, 0)
	m, _ = press(t, m, 's', tea.ModCtrl)
	require.Equal(t, review, m.mode)
	m.View()
	save, ok := m.ui.Click(button{box: dialogButtonID, key: keyYes}.id())
	require.True(t, ok)
	require.NotNil(t, save)
	m, _ = press(t, m, tea.KeyEscape, 0)
	m, _ = press(t, m, 'c', tea.ModCtrl)
	require.Equal(t, discard, m.mode)
	next, cmd := m.Update(save())
	m = next.(Model)
	assert.Equal(t, discard, m.mode, "review's save does not answer the discard confirmation")
	assert.Nil(t, cmd)
	assert.Len(t, m.changes(), 1)
	data, err := os.ReadFile(path) //nolint:gosec // Test-owned temporary file.
	require.NoError(t, err)
	assert.Equal(t, "version = 1\n", string(data))
}

func TestShortTerminalKeepsDiscardChoices(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 60, Height: 7}, {Width: 30, Height: 10}, {Width: 20, Height: 4}} {
		m, _ := openSized(t, "version = 1\n")
		m, _ = press(t, m, tea.KeyEnter, 0)
		next, _ := m.Update(size)
		m = next.(Model)
		m, _ = press(t, m, 'q', 0)
		require.Equal(t, discard, m.mode)
		view := ansi.Strip(m.View().Content)
		assert.Contains(t, view, "Keep editing n", "at %dx%d", size.Width, size.Height)
		assert.Contains(t, view, "Discard y", "at %dx%d", size.Width, size.Height)
		if size.Height >= 7 {
			assert.Contains(t, view, "Discard unsaved edits", "at %dx%d", size.Width, size.Height)
		}
	}
}

func TestTextEditorOpensWithCursorInView(t *testing.T) {
	lines := make([]string, 10)
	for i := range lines {
		lines[i] = "echo " + strconv.Itoa(i)
	}
	m, _ := openSized(t, "version = 1\n[workspace_defaults]\nstartup = \"\"\"\n"+strings.Join(lines, "\n")+"\"\"\"\n")
	m = selectField(t, m, "workspace_defaults.startup")
	m, _ = press(t, m, tea.KeyEnter, 0)
	require.Equal(t, editing, m.mode)
	require.Greater(t, len(lines), m.area.Height(), "the value is taller than the editor")
	view := m.View()
	require.NotNil(t, view.Cursor, "the opening frame shows where typing goes")
	r, ok := m.ui.Frame().Rect(editorID)
	require.True(t, ok)
	assert.Less(t, view.Cursor.Y, r.Max.Y)
	assert.Contains(t, ansi.Strip(view.Content), "echo 9", "the line being edited is in view")
}

func TestLateClickOutsideIgnoredOnceItsDialogCloses(t *testing.T) {
	m, _ := openSized(t, "version = 1\n")
	m = selectField(t, m, "naming.path_components")
	m, _ = press(t, m, tea.KeyEnter, 0)
	m.input.SetValue("0")
	m, _ = press(t, m, tea.KeyEnter, 0)
	require.NotEmpty(t, m.problem)
	m.View()
	outside := m.ui.ClickAt(0, 0)
	require.NotNil(t, outside)
	m, _ = press(t, m, tea.KeyEscape, 0)
	require.Empty(t, m.problem)
	next, _ := m.Update(outside())
	m = next.(Model)
	assert.Equal(t, editing, m.mode, "the message's dismissal does not cancel the editor beneath")
	assert.Equal(t, "0", m.input.Value())
}

func TestHiddenReviewIgnoresEnter(t *testing.T) {
	m, path := openSized(t, "version = 1\n")
	m, _ = press(t, m, tea.KeyEnter, 0)
	m, _ = press(t, m, 's', tea.ModCtrl)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 50, Height: 10})
	m = next.(Model)
	m, cmd := press(t, m, tea.KeyEnter, 0)
	assert.Equal(t, review, m.mode, "below the minimum size the review is not drawn, so its buttons take no keys")
	assert.Nil(t, cmd)
	data, err := os.ReadFile(path) //nolint:gosec // Test-owned temporary file.
	require.NoError(t, err)
	assert.Equal(t, "version = 1\n", string(data))
}

func TestLongReviewScrollsWithWheelAndSaysSo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	require.NoError(t, os.WriteFile(path, []byte("version = 1\n"), 0600))
	m, err := Open(config.LoadOptions{Path: path}, nil)
	require.NoError(t, err)
	next, _ := m.Update(tea.WindowSizeMsg{Width: minWidth, Height: minHeight})
	m = next.(Model)
	for range 7 {
		m, _ = press(t, m, tea.KeyEnter, 0)
		m, _ = press(t, m, tea.KeyDown, 0)
	}
	require.Len(t, m.changes(), 7)
	m, _ = press(t, m, 's', tea.ModCtrl)
	view := m.View()
	content := ansi.Strip(view.Content)
	assert.Contains(t, content, "lines 1–", "a clipped review says more follows")
	lines := strings.Split(content, "\n")
	y := slices.IndexFunc(lines, func(line string) bool { return strings.Contains(line, "picker.show_icons") })
	require.GreaterOrEqual(t, y, 0)
	cmd := view.OnMouse(tea.MouseWheelMsg{X: strings.Index(lines[y], "Show"), Y: y, Button: tea.MouseWheelDown})
	require.NotNil(t, cmd)
	msg := cmd()
	for batch, ok := msg.(tea.BatchMsg); ok; batch, ok = msg.(tea.BatchMsg) {
		require.Len(t, batch, 1)
		msg = batch[0]()
	}
	next, _ = m.Update(msg)
	m = next.(Model)
	assert.Equal(t, 1, m.offset, "the wheel scrolls the review")
	for range 50 {
		m, _ = press(t, m, tea.KeyDown, 0)
	}
	m, _ = press(t, m, tea.KeyUp, 0)
	assert.Less(t, m.offset, len(m.reviewLines())-m.bodyRows(), "scrolling stops at the end, so one up moves back at once")
}
