package picker

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/fullerzz/rex-plugin-sesh/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//nolint:ireturn // Mirror Bubble Tea Update for the two key presses.
func confirmSelectedClose(t *testing.T, m teaModel) (tea.Model, tea.Cmd) {
	t.Helper()
	next, _ := m.Update(tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl})
	require.NotNil(t, next.(teaModel).pendingClose)
	return next.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
}

func TestCloseConfirmation(t *testing.T) {
	local := model.Session{Source: "rex", Name: "api", SessionID: "session:1"}
	remote := local
	remote.Machine = "build"
	var closed string
	m := newTeaModel([]model.Session{remote, local}, Options{Backend: &fakeBackend{
		closeWorkspace: func(_ context.Context, ref string) error { closed = ref; return nil },
		reloadPicker:   func(context.Context) (ReloadResult, error) { return ReloadResult{}, errors.New("offline") },
	}})
	m.width, m.height = 80, 14
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl})
	require.Nil(t, cmd)
	view := ansi.Strip(next.View().Content)
	assert.Contains(t, view, `Close "[build] api"?`)
	assert.Contains(t, view, "y close · esc cancel")
	for _, key := range []rune{tea.KeyEscape, tea.KeyEnter, 'n'} {
		cancelled, cancelCmd := next.(teaModel).update(tea.KeyPressMsg{Code: key})
		assert.Nil(t, cancelled.(teaModel).pendingClose)
		assert.Nil(t, cancelCmd)
	}
	assert.Empty(t, closed)
	next, cmd = next.(teaModel).update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	require.NotNil(t, cmd)
	next, _ = next.Update(cmd())
	assert.Equal(t, remote.Ref(), closed)
	assert.Equal(t, []model.Session{local}, next.(teaModel).list.All)
}

func TestCloseConfirmationDistinguishesDuplicateLabels(t *testing.T) {
	name := strings.Repeat("long-label", 10)
	rows := []model.Session{
		{Source: "rex", Name: name, SessionID: "session:01a1b790-0e60-776e-9d92-8ecb21782325"},
		{Source: "rex", Name: name, SessionID: "session:01a1b790-0e60-776e-9d92-8ecb21782326"},
	}
	m := newTeaModel(rows, Options{Backend: &fakeBackend{}, DisplayOptions: DisplayOptions{HidePreview: true}})
	m.width, m.height = 54, 12
	for i, row := range rows {
		m.list.Selected = i
		next, _ := m.Update(tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl})
		view := ansi.Strip(next.View().Content)
		assert.Contains(t, view, row.SessionID)
		assert.NotContains(t, view, rows[1-i].SessionID)
	}
}

func TestCloseNeedsVisibleConfirmationAfterResize(t *testing.T) {
	row := model.Session{Source: "rex", Name: "api", SessionID: "session:01a1b790-0e60-776e-9d92-8ecb21782325"}
	m := newTeaModel([]model.Session{row}, Options{Backend: &fakeBackend{}})
	m.width, m.height = 80, 14
	next, _ := m.Update(tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl})
	yes := tea.KeyPressMsg{Code: 'y', Text: "y"}
	for _, size := range []tea.WindowSizeMsg{{Width: 40, Height: 4}, {Width: 36, Height: 7}, {Width: 80, Height: 5}} {
		next, _ = next.Update(size)
		require.Contains(t, ansi.Strip(next.View().Content), "Resize")
		next, _ = next.Update(yes)
		assert.Empty(t, next.(teaModel).closingSessionID)
		require.NotNil(t, next.(teaModel).pendingClose)
	}
	next, _ = next.Update(tea.WindowSizeMsg{Width: 48, Height: 6})
	view := ansi.Strip(next.View().Content)
	require.Contains(t, view, row.SessionID)
	require.Contains(t, view, "All programs in this session will stop.")
	require.Contains(t, view, "y close · esc cancel")
	next, cmd := next.Update(yes)
	require.NotNil(t, cmd)
	assert.Equal(t, row.SessionID, next.(teaModel).closingSessionID)
}

func TestCloseWaitsForHostDiscovery(t *testing.T) {
	rows := []model.Session{{Source: "rex", Name: "api", SessionID: "session:1"}}
	closed := false
	m := newTeaModel(rows, Options{
		LoadSessions: func() (ReloadResult, error) { return ReloadResult{Sessions: rows}, nil },
		Backend: &fakeBackend{closeWorkspace: func(context.Context, string) error {
			closed = true
			return nil
		}},
	})
	key := tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl}
	next, cmd := m.Update(key)
	if cmd != nil {
		executeTeaCommand(cmd)
	}
	assert.Nil(t, next.(teaModel).pendingClose)
	assert.Contains(t, next.(teaModel).closeError, "host discovery")
	assert.False(t, closed)

	next, _ = next.Update(sessionsLoadedMsg{result: ReloadResult{Sessions: rows}})
	next, _ = next.Update(key)
	assert.NotNil(t, next.(teaModel).pendingClose)
}

func TestCloseProtectsPickerSession(t *testing.T) {
	m := newTeaModel([]model.Session{{Source: "rex", SessionID: "session:1", Attached: true}}, Options{Backend: &fakeBackend{}})
	next, _ := m.Update(tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl})
	assert.Nil(t, next.(teaModel).pendingClose)
	assert.Empty(t, next.(teaModel).closingSessionID)
	assert.Contains(t, next.(teaModel).closeError, "running the picker")
}

func TestCurrentSessionRowShowsMarker(t *testing.T) {
	current := ansi.Strip(row(model.Session{Source: "rex", Name: "api", SessionID: "session:1", Attached: true}, false, 80, false, ""))
	other := ansi.Strip(row(model.Session{Source: "rex", Name: "web", SessionID: "session:2"}, false, 80, false, ""))
	assert.True(t, strings.HasPrefix(current, "◆   [rex]"), current)
	assert.NotContains(t, other, "◆")
}

// The marker sits in the rail, so an agent's status glyph still shows.
func TestCurrentMarkerKeepsTheAgentStatus(t *testing.T) {
	got := ansi.Strip(row(model.Session{Source: "rex", Name: "api", SessionID: "session:1", Attached: true, AgentStatus: "done"}, false, 80, false, ""))
	assert.True(t, strings.HasPrefix(got, "◆ ● [rex]"), got)
	selected := ansi.Strip(row(model.Session{Source: "rex", Name: "api", SessionID: "session:1", Attached: true}, true, 80, false, ""))
	assert.True(t, strings.HasPrefix(selected, "┃"), "the selection rail wins on the selected row")
}

// Without history or agent statuses every sort mode keeps rex ls order.
func TestSortModesKeepRexOrderWithoutHistory(t *testing.T) {
	items := []model.Session{
		{Source: "rex", Name: "c", SessionID: "session:3"},
		{Source: "rex", Name: "a", SessionID: "session:1"},
		{Source: "rex", Name: "b", SessionID: "session:2"},
	}
	for _, mode := range []string{workspaceSortWorkspace, workspaceSortRecent, workspaceSortAgent} {
		m := newTeaModel(items, Options{DisplayOptions: DisplayOptions{WorkspaceSort: mode}})
		require.Equal(t, []string{"c", "a", "b"}, sessionNames(m.list.All), mode)
		next, _ := m.toggleWorkspaceSort()
		assert.Equal(t, []string{"c", "a", "b"}, sessionNames(next.list.All), "after toggling from "+mode)
	}
}

func TestRemoteDiscoveryPreservesFilteredSelection(t *testing.T) {
	local := model.Session{Source: "rex", SessionID: "local", Name: "api-local"}
	remote := model.Session{Source: "rex", Machine: "build", SessionID: "remote", Name: "api-remote"}
	moved := local
	moved.Path = "/new/path"
	load := func() (ReloadResult, error) {
		return ReloadResult{Sessions: []model.Session{remote, moved}}, nil
	}
	m := newTeaModel([]model.Session{local}, Options{LoadSessions: load})
	assert.Regexp(t, "╰─+ ∙∙∙ Resolving hosts ─*╯", ansi.Strip(m.View().Content))
	m.list.Filter("api")
	result, err := load()
	require.NoError(t, err)
	updated, _ := m.Update(sessionsLoadedMsg{result: result})
	assert.NotContains(t, ansi.Strip(updated.View().Content), "Resolving hosts")
	list := updated.(teaModel).list
	require.Len(t, list.Filtered, 2)
	selected, ok := list.Current()
	require.True(t, ok)
	assert.Equal(t, moved, selected)
	assert.Equal(t, "api", list.Query)
}

func TestDiscoveryStatusInShortPane(t *testing.T) {
	m := newTeaModel(nil, Options{LoadSessions: func() (ReloadResult, error) { return ReloadResult{}, nil }})
	m.width, m.height = 80, 8
	require.Less(t, m.bodyRows(), panelFrameRows+1)
	assert.Contains(t, ansi.Strip(m.View().Content), "∙∙∙ Resolving hosts")
}

func TestDiscoveryFailureKeepsLocalRows(t *testing.T) {
	local := []model.Session{{Source: "rex", Name: "api", SessionID: "local"}}
	load := func() (ReloadResult, error) { return ReloadResult{}, errors.New("discovery failed") }
	m := newTeaModel(local, Options{LoadSessions: load})
	result, err := load()
	next, _ := m.Update(sessionsLoadedMsg{result: result, err: err})
	m = next.(teaModel)
	assert.Equal(t, local, m.list.All)
	assert.NotContains(t, ansi.Strip(m.View().Content), "Resolving hosts")
	assert.Equal(t, "discovery failed", m.toastText)
}

func TestDiscoverySpinnerTicks(t *testing.T) {
	t.Setenv("REX_SESH_REDUCE_MOTION", "0")
	m := newTeaModel(nil, Options{LoadSessions: func() (ReloadResult, error) { return ReloadResult{}, nil }})
	frame, agent := m.discoverySpinner.View(), m.agentSpinner.View()
	tick := m.discoverySpinner.Tick()
	m.reduceMotion = true
	still, cmd := m.update(tick)
	assert.Nil(t, cmd)
	assert.Equal(t, frame, still.(teaModel).discoverySpinner.View())
	m.reduceMotion = false
	next, cmd := m.update(tick)
	require.NotNil(t, cmd)
	m = next.(teaModel)
	assert.NotEqual(t, frame, m.discoverySpinner.View())
	assert.Equal(t, agent, m.agentSpinner.View())
	done, _ := m.update(sessionsLoadedMsg{})
	m = done.(teaModel)
	_, cmd = m.update(m.discoverySpinner.Tick())
	assert.Nil(t, cmd)
}

func TestEnterWaitsForRemoteMatch(t *testing.T) {
	m := newTeaModel(nil, Options{LoadSessions: func() (ReloadResult, error) { return ReloadResult{}, nil }})
	m.list.Filter("remote")
	next, cmd := m.chooseCurrent()
	assert.Nil(t, cmd)
	assert.False(t, next.chosen)
}
