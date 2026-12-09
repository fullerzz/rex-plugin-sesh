package picker

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/fullerzz/rex-plugin-sesh/internal/config"
	sessionmodel "github.com/fullerzz/rex-plugin-sesh/internal/model"
	"github.com/fullerzz/rex-plugin-sesh/internal/settings"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSettingsRoundTripRestoresPicker(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	items := []sessionmodel.Session{{Name: "alpha", Path: "/alpha"}, {Name: "beta", Path: "/beta"}}
	opts := Options{DisplayOptions: DisplayOptions{Context: context.Background(), HidePreview: true}}
	backend := &fakeBackend{}
	opts.Backend = backend
	backend.openSettings = func() (settings.Model, error) { return settings.Open(config.LoadOptions{Path: path}, nil) }
	backend.reloadSettings = func(_ context.Context, result settings.Result) (DisplayOptions, ReloadResult, error) {
		assert.True(t, result.Saved)
		next := opts.DisplayOptions
		next.HidePath = true
		next.WorkspaceSort = "recent"
		return next, ReloadResult{Sessions: items}, nil
	}
	m := newTeaModel(items, opts)
	m.width, m.height = 80, 24
	m.input.SetValue("a")
	m.list.Filter("a")
	m.list.Selected = 1
	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	m = updated.(teaModel)
	require.NotNil(t, cmd)
	updated, _ = m.Update(cmd())
	m = updated.(teaModel)
	require.NotNil(t, m.settings)
	updated, cmd = m.Update(statusRefreshTickMsg{})
	assert.Nil(t, cmd, "background refresh must not run behind settings")
	m = updated.(teaModel)
	updated, cmd = m.Update(settings.DoneMsg{Result: settings.Result{Path: path, Saved: true}})
	require.NotNil(t, cmd)
	m = updated.(teaModel)
	updated, _ = m.Update(cmd())
	m = updated.(teaModel)
	assert.Nil(t, m.settings)
	assert.Same(t, backend, m.backend)
	updated, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	require.NotNil(t, cmd, "settings remains callable after save")
	assert.True(t, updated.(teaModel).settingsBusy)
	assert.True(t, m.hidePath)
	assert.Equal(t, "recent", m.workspaceSort)
	assert.Equal(t, "a", m.list.Query)
	current, ok := m.list.Current()
	require.True(t, ok)
	assert.Equal(t, "beta", current.Name)
}

func TestSettingsShortcutDoesNotStealPreviewBinding(t *testing.T) {
	binding := "f2"
	m := newTeaModel([]sessionmodel.Session{{Name: "alpha", Path: "/alpha"}}, Options{DisplayOptions: DisplayOptions{CyclePreviewModeKey: &binding}, Backend: &fakeBackend{openSettings: func() (settings.Model, error) { return settings.Model{}, nil }}})
	assert.Equal(t, "ctrl+,", m.settingsKey())
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	require.NotNil(t, cmd)
	assert.False(t, next.(teaModel).settingsBusy)
	assert.True(t, next.(teaModel).panePreview)
}

func TestSettingsReloadCanBeCancelled(t *testing.T) {
	started := make(chan context.Context, 1)
	m := newTeaModel(nil, Options{DisplayOptions: DisplayOptions{HidePreview: true}, Backend: &fakeBackend{reloadSettings: func(ctx context.Context, _ settings.Result) (DisplayOptions, ReloadResult, error) {
		started <- ctx
		<-ctx.Done()
		return DisplayOptions{}, ReloadResult{}, ctx.Err()
	}}})
	m.settings = &settings.Model{}
	next, reload := m.Update(settings.DoneMsg{Result: settings.Result{Saved: true}})
	m = next.(teaModel)
	require.NotNil(t, reload)
	require.NotNil(t, m.settingsCancel)
	t.Cleanup(m.settingsCancel)
	finished := make(chan tea.Msg, 1)
	go func() { finished <- reload() }()
	var ctx context.Context
	select {
	case ctx = <-started:
	case <-time.After(time.Second):
		t.Fatal("reload did not start")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	m = next.(teaModel)
	require.ErrorIs(t, ctx.Err(), context.Canceled)
	select {
	case result := <-finished:
		_, quit := m.Update(result)
		require.NotNil(t, quit)
		assert.IsType(t, tea.QuitMsg{}, quit())
	case <-time.After(time.Second):
		t.Fatal("reload did not stop after Ctrl+C")
	}
}

func TestSettingsOpeningKeepsQuitKeyActive(t *testing.T) {
	m := newTeaModel(nil, Options{DisplayOptions: DisplayOptions{HidePreview: true}})
	m.settingsBusy = true
	_, quit := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	require.NotNil(t, quit)
	assert.IsType(t, tea.QuitMsg{}, quit())
}

func TestSettingsSaveRetainsBackendOperationsAndRefreshesMetadata(t *testing.T) {
	items := []sessionmodel.Session{{Source: "rex", Name: "alpha", SessionID: "w1"}, {Source: "rex", Name: "beta", SessionID: "w2"}}
	closed := ""
	refreshed := false
	backend := &fakeBackend{
		closeWorkspace:       func(_ context.Context, id string) error { closed = id; return nil },
		refreshAgentStatuses: func() (map[string]string, error) { refreshed = true; return map[string]string{"w1": "idle"}, nil },
		reloadPicker: func(context.Context) (ReloadResult, error) {
			return ReloadResult{Sessions: []sessionmodel.Session{items[1]}, RecentSessionIDs: []string{"w2"}}, nil
		},
	}
	m := newTeaModel(items, Options{DisplayOptions: DisplayOptions{HidePreview: true, RecentSessionIDs: []string{"w1"}}, Backend: backend})
	m.settings = &settings.Model{}
	updated, _ := m.Update(settingsReloadedMsg{options: DisplayOptions{HidePreview: true, WorkspaceSort: "recent"}, result: ReloadResult{Sessions: items, RecentSessionIDs: []string{"w2", "w1"}, LastSessionID: "w2", RexSessions: items}})
	m = updated.(teaModel)
	assert.Same(t, backend, m.backend)
	assert.Equal(t, []string{"w2", "w1"}, m.recentSessionIDs)
	assert.Equal(t, "w2", m.lastSessionID)
	assert.Len(t, m.rexSessions, 2)
	assert.Equal(t, []string{"beta", "alpha"}, sessionNames(m.list.All))
	_, statusCmd := m.Update(statusRefreshTickMsg{generation: m.refreshGeneration})
	require.NotNil(t, statusCmd)
	statusCmd()
	assert.True(t, refreshed)
	updated, closeCmd := m.Update(tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl})
	require.NotNil(t, closeCmd)
	m = updated.(teaModel)
	updated, _ = m.Update(closeCmd())
	m = updated.(teaModel)
	assert.Equal(t, "w1", closed)
	assert.Equal(t, []string{"w2"}, m.recentSessionIDs)
}

func TestSettingsReloadErrorRetainsPickerAndBackend(t *testing.T) {
	backend := &fakeBackend{}
	m := newTeaModel([]sessionmodel.Session{{Name: "alpha"}}, Options{DisplayOptions: DisplayOptions{HidePreview: true}, Backend: backend})
	m.settings = &settings.Model{}
	updated, _ := m.Update(settingsReloadedMsg{err: context.Canceled})
	m = updated.(teaModel)
	assert.Same(t, backend, m.backend)
	assert.Equal(t, []string{"alpha"}, sessionNames(m.list.All))
	assert.Contains(t, m.closeError, "picker reload failed")
}

func TestOpenSettingsKeyIsConfigurable(t *testing.T) {
	binding := "alt+s"
	m := newTeaModel([]sessionmodel.Session{{Name: "alpha", Path: "/alpha"}}, Options{DisplayOptions: DisplayOptions{HidePreview: true, OpenSettingsKey: &binding}, Backend: &fakeBackend{}})
	assert.True(t, strings.HasPrefix(ansi.Strip(m.footerText()), "alt+s settings · "))

	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	assert.False(t, next.(teaModel).settingsBusy, "f2 no longer opens settings")

	next, cmd := m.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModAlt})
	require.NotNil(t, cmd)
	assert.True(t, next.(teaModel).settingsBusy)
}

func TestDisabledOpenSettingsKeyLeavesTheLink(t *testing.T) {
	binding := ""
	m := newTeaModel([]sessionmodel.Session{{Name: "alpha", Path: "/alpha"}}, Options{DisplayOptions: DisplayOptions{HidePreview: true, OpenSettingsKey: &binding}, Backend: &fakeBackend{}})
	assert.True(t, strings.HasPrefix(ansi.Strip(m.footerText()), "settings · "))
	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	assert.False(t, next.(teaModel).settingsBusy)
}

func TestFooterSettingsLinkOpensSettings(t *testing.T) {
	for _, binding := range []string{"f2", ""} {
		t.Run("key "+binding, func(t *testing.T) {
			m := newTeaModel([]sessionmodel.Session{{Name: "alpha", Path: "/alpha"}}, Options{DisplayOptions: DisplayOptions{HidePreview: true, OpenSettingsKey: &binding}, Backend: &fakeBackend{}})
			m.width, m.height = 100, 12
			view := m.View()
			link, ok := m.ui.Frame().Rect(settingsLinkID)
			require.True(t, ok, "the footer shows the settings link")
			row := []rune(strippedLines(view.Content)[link.Min.Y])
			require.LessOrEqual(t, link.Max.X, len(row))
			assert.Equal(t, "settings", string(row[link.Min.X:link.Max.X]), "the link covers the word it draws")

			click := func(x int) tea.Cmd {
				view.OnMouse(tea.MouseClickMsg{X: x, Y: link.Min.Y, Button: tea.MouseLeft})
				return view.OnMouse(tea.MouseReleaseMsg{X: x, Y: link.Min.Y, Button: tea.MouseLeft})
			}
			assert.Nil(t, click(link.Max.X+3), "the help beside the link does not open settings")
			cmd := click(link.Min.X)
			require.NotNil(t, cmd)
			msg := previewResult(cmd)
			require.Equal(t, settingsClickedMsg{}, msg)

			next, open := m.Update(msg)
			require.NotNil(t, open)
			assert.True(t, next.(teaModel).settingsBusy)
		})
	}
}

func TestFooterHasNoSettingsLinkWithoutBackend(t *testing.T) {
	m := newTeaModel([]sessionmodel.Session{{Name: "alpha", Path: "/alpha"}}, Options{DisplayOptions: DisplayOptions{HidePreview: true}})
	m.width, m.height = 100, 12
	view := m.View()
	_, ok := m.ui.Frame().Rect(settingsLinkID)
	assert.False(t, ok)
	assert.NotContains(t, ansi.Strip(view.Content), "settings")
}

func TestOpenSettingsKeyMatchesShiftedBindings(t *testing.T) {
	for _, tc := range []struct {
		binding string
		key     tea.KeyPressMsg
	}{
		{"P", tea.KeyPressMsg{Code: 'p', Mod: tea.ModShift, Text: "P"}},
		{"?", tea.KeyPressMsg{Code: '/', Mod: tea.ModShift, Text: "?"}},
		{"ctrl+shift+p", tea.KeyPressMsg{Code: 'p', ShiftedCode: 'P', Mod: tea.ModCtrl | tea.ModShift}},
		{"alt+shift+/", tea.KeyPressMsg{Code: '/', ShiftedCode: '?', Mod: tea.ModAlt | tea.ModShift}},
	} {
		m := newTeaModel(nil, Options{DisplayOptions: DisplayOptions{HidePreview: true, OpenSettingsKey: &tc.binding}, Backend: &fakeBackend{}})
		updated, _ := m.Update(tc.key)
		assert.True(t, updated.(teaModel).settingsBusy, "binding %q", tc.binding)
	}
}

func TestNarrowFooterDropsSettingsLink(t *testing.T) {
	binding := "f2"
	m := newTeaModel([]sessionmodel.Session{{Name: "alpha", Path: "/alpha"}}, Options{DisplayOptions: DisplayOptions{HidePreview: true, OpenSettingsKey: &binding}, Backend: &fakeBackend{}})
	m.width, m.height = 12, 12
	m.View()
	_, ok := m.ui.Frame().Rect(settingsLinkID)
	assert.False(t, ok, "a link cut short is not clickable")
}

func TestFooterLeavesOutKeysTheBindingsTake(t *testing.T) {
	for _, tc := range []struct{ settings, preview, want string }{
		{"f2", "ctrl+o", "f2 settings · enter select · ctrl+j/k · ctrl+r rex order · ctrl+x close · esc exit"},
		{"esc", "ctrl+o", "esc settings · enter select · ctrl+j/k · ctrl+r rex order · ctrl+x close · ctrl+c exit"},
		{"enter", "ctrl+o", "enter settings · ctrl+j/k · ctrl+r rex order · ctrl+x close · esc exit"},
		{"ctrl+r", "ctrl+o", "ctrl+r settings · enter select · ctrl+j/k · ctrl+x close · esc exit"},
		{"ctrl+j", "ctrl+o", "ctrl+j settings · enter select · ctrl+k · ctrl+r rex order · ctrl+x close · esc exit"},
		{"ctrl+x", "ctrl+o", "ctrl+x settings · enter select · ctrl+j/k · ctrl+r rex order · esc exit"},
		{"f2", "esc", "f2 settings · enter select · ctrl+j/k · ctrl+r rex order · ctrl+x close · ctrl+c exit"},
		{"ctrl+c", "esc", "ctrl+c settings · enter select · ctrl+j/k · ctrl+r rex order · ctrl+x close"},
	} {
		t.Run(tc.settings+" and "+tc.preview, func(t *testing.T) {
			m := newTeaModel([]sessionmodel.Session{{Name: "alpha", Path: "/alpha"}}, Options{DisplayOptions: DisplayOptions{HidePreview: true, OpenSettingsKey: &tc.settings, CyclePreviewModeKey: &tc.preview}, Backend: &fakeBackend{}})
			assert.Equal(t, tc.want, ansi.Strip(m.footerText()))
		})
	}
}

func TestCtrlCQuitsWhenSettingsTakesEsc(t *testing.T) {
	binding := "esc"
	m := newTeaModel([]sessionmodel.Session{{Name: "alpha", Path: "/alpha"}}, Options{DisplayOptions: DisplayOptions{HidePreview: true, OpenSettingsKey: &binding}, Backend: &fakeBackend{}})
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	require.NotNil(t, cmd)
	assert.IsType(t, tea.QuitMsg{}, previewResult(cmd))
}

func TestFooterKeepsKeysWithoutBackend(t *testing.T) {
	binding := "esc"
	m := newTeaModel([]sessionmodel.Session{{Name: "alpha", Path: "/alpha"}}, Options{DisplayOptions: DisplayOptions{HidePreview: true, OpenSettingsKey: &binding}})
	assert.Equal(t, "enter select · ctrl+j/k · ctrl+r rex order · ctrl+x close · esc exit", ansi.Strip(m.footerText()))
}

func TestSettingsKeyOnPickerKeyStillWorksWhileBusy(t *testing.T) {
	binding := "esc"
	m := newTeaModel([]sessionmodel.Session{{Name: "alpha", Path: "/alpha"}}, Options{DisplayOptions: DisplayOptions{HidePreview: true, OpenSettingsKey: &binding}, Backend: &fakeBackend{}})
	m.closingSessionID = "w1"
	m.cancelWorkspaceClose = func() {}
	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	assert.True(t, next.(teaModel).quitAfterWorkspaceClose, "esc still cancels the close and quits")
	assert.False(t, next.(teaModel).settingsBusy)
}

func TestSettingsLinkIgnoredWhileBusy(t *testing.T) {
	m := newTeaModel([]sessionmodel.Session{{Name: "alpha", Path: "/alpha"}}, Options{DisplayOptions: DisplayOptions{HidePreview: true}, Backend: &fakeBackend{}})
	m.switchingKey = "alpha"
	next, cmd := m.Update(settingsClickedMsg{})
	assert.False(t, next.(teaModel).settingsBusy)
	assert.Nil(t, cmd)
}

func TestUnboundSettingsKeyKeepsListFocusWhileBusy(t *testing.T) {
	m := newTeaModel([]sessionmodel.Session{{Name: "alpha", Path: "/alpha"}}, Options{DisplayOptions: DisplayOptions{HidePreview: true}, Backend: &fakeBackend{}})
	m.listFocused = true
	m.input.Blur()
	m.closingSessionID = "w1"
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	assert.True(t, next.(teaModel).listFocused, "f2 does nothing while a close runs")
	assert.False(t, next.(teaModel).settingsBusy)
	assert.Nil(t, cmd)
}

// TestEmbeddedSettingsTakeClicks clicks the settings editor inside the
// picker, where the picker's view passes on the editor's mouse handlers.
func TestEmbeddedSettingsTakeClicks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	backend := &fakeBackend{openSettings: func() (settings.Model, error) { return settings.Open(config.LoadOptions{Path: path}, nil) }}
	m := newTeaModel([]sessionmodel.Session{{Name: "alpha", Path: "/alpha"}}, Options{DisplayOptions: DisplayOptions{HidePreview: true}, Backend: backend})
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 90, Height: 28})
	updated, open := updated.(teaModel).Update(tea.KeyPressMsg{Code: tea.KeyF2})
	require.NotNil(t, open)
	updated, _ = updated.(teaModel).Update(open())
	m = updated.(teaModel)
	require.NotNil(t, m.settings)
	assert.NotEqual(t, tea.MouseModeNone, m.View().MouseMode, "the terminal reports clicks to settings")

	click := func(text string) {
		t.Helper()
		view := m.View()
		y := slices.IndexFunc(strippedLines(view.Content), func(line string) bool { return strings.Contains(line, text) })
		require.GreaterOrEqual(t, y, 0, "%q is on screen", text)
		x := ansi.StringWidth(strippedLines(view.Content)[y][:strings.Index(strippedLines(view.Content)[y], text)])
		var cmd tea.Cmd
		for _, msg := range []tea.MouseMsg{tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft}, tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft}} {
			cmd = view.OnMouse(msg)
			updated, _ := m.Update(msg)
			m = updated.(teaModel)
		}
		require.NotNil(t, cmd, "clicking %q does something", text)
		updated, _ := m.Update(previewResult(cmd))
		m = updated.(teaModel)
	}

	click("Show icons")
	assert.Contains(t, ansi.Strip(m.View().Content), "1 pending changes")
	click("Review")
	assert.Contains(t, ansi.Strip(m.View().Content), "Review changes")
	click("Keep editing")
	assert.NotContains(t, ansi.Strip(m.View().Content), "Review changes")
}
