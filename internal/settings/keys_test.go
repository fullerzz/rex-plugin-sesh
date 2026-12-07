package settings

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/fullerzz/rex-plugin-sesh/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func openKeysEditor(t *testing.T, body string) (Model, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	require.NoError(t, os.WriteFile(path, []byte(body), 0600))
	doc, err := config.OpenSettings(config.LoadOptions{Path: path})
	require.NoError(t, err)
	return newModel(doc), path
}

func selectField(t *testing.T, m Model, key string) Model {
	t.Helper()
	for i, f := range m.fields {
		if f.key == key {
			m.cursor = i
			return m
		}
	}
	require.FailNow(t, "no field "+key)
	return m
}

// setText edits a text field the way a user does: enter, type, ctrl+s.
func setText(t *testing.T, m Model, key, value string) Model {
	t.Helper()
	m = selectField(t, m, key)
	m, _ = press(t, m, tea.KeyEnter, 0)
	m.area.SetValue(value)
	m, _ = press(t, m, 's', tea.ModCtrl)
	require.Equal(t, form, m.mode, m.problem)
	return m
}

func fieldValue(t *testing.T, m Model, key string) any {
	t.Helper()
	return m.fields[selectField(t, m, key).cursor].value
}

func savedOpenSettingsKey(t *testing.T, m Model, path string) string {
	t.Helper()
	require.NoError(t, m.doc.Save(m.changes()))
	cfg, _, err := config.Load(config.LoadOptions{Path: path})
	require.NoError(t, err)
	return cfg.Keys.OpenSettings
}

func TestUnsetSettingsKeyFollowsDraftPreviewKey(t *testing.T) {
	m, path := openKeysEditor(t, "version = 1\n[keys]\ncycle_preview_mode = \"f2\"\n")
	assert.Equal(t, "ctrl+,", fieldValue(t, m, "keys.open_settings"))

	m = setText(t, m, "keys.cycle_preview_mode", "alt+p")
	assert.Equal(t, "f2", fieldValue(t, m, "keys.open_settings"), "the row shows the key that works after saving")
	assert.NotContains(t, m.changes(), "keys.open_settings")
	assert.Equal(t, "f2", savedOpenSettingsKey(t, m, path))
}

func TestTypedSettingsKeySurvivesPreviewKeyChange(t *testing.T) {
	m, path := openKeysEditor(t, "version = 1\n[keys]\ncycle_preview_mode = \"f2\"\n")
	m = setText(t, m, "keys.cycle_preview_mode", "alt+p")
	m = setText(t, m, "keys.open_settings", "ctrl+,")
	assert.Equal(t, "ctrl+,", m.changes()["keys.open_settings"])
	assert.Equal(t, "ctrl+,", savedOpenSettingsKey(t, m, path))
}

func TestConfirmedInheritedSettingsKeyIsWritten(t *testing.T) {
	m, path := openKeysEditor(t, "version = 1\n[keys]\ncycle_preview_mode = \"f2\"\n")
	m = setText(t, m, "keys.open_settings", "ctrl+,")
	m = setText(t, m, "keys.cycle_preview_mode", "alt+p")
	assert.Equal(t, "ctrl+,", fieldValue(t, m, "keys.open_settings"), "a confirmed key no longer follows the preview key")
	assert.Equal(t, "ctrl+,", savedOpenSettingsKey(t, m, path))
}

func TestPreviewKeyOnF2MovesUnsetSettingsKey(t *testing.T) {
	m, path := openKeysEditor(t, "version = 1\n")
	m = setText(t, m, "keys.cycle_preview_mode", "f2")
	assert.Equal(t, "ctrl+,", fieldValue(t, m, "keys.open_settings"))
	m, _ = press(t, m, 'r', tea.ModCtrl)
	assert.Equal(t, "f2", fieldValue(t, m, "keys.open_settings"), "reverting the preview key restores the row")
	m = setText(t, m, "keys.cycle_preview_mode", "f2")
	assert.Equal(t, "ctrl+,", savedOpenSettingsKey(t, m, path))
}

func TestExplicitSettingsKeyIgnoresPreviewKey(t *testing.T) {
	m, path := openKeysEditor(t, "version = 1\n[keys]\nopen_settings = \"f3\"\n")
	m = setText(t, m, "keys.cycle_preview_mode", "f2")
	assert.Equal(t, "f3", fieldValue(t, m, "keys.open_settings"))
	assert.Equal(t, "f3", savedOpenSettingsKey(t, m, path))
}

func TestRevertedSettingsKeyFollowsPreviewKeyAgain(t *testing.T) {
	m, _ := openKeysEditor(t, "version = 1\n")
	m = setText(t, m, "keys.open_settings", "alt+s")
	m, _ = press(t, m, 'r', tea.ModCtrl)
	m = setText(t, m, "keys.cycle_preview_mode", "f2")
	assert.Equal(t, "ctrl+,", fieldValue(t, m, "keys.open_settings"))
	assert.NotContains(t, m.changes(), "keys.open_settings")
}

func TestSettingsKeySetInAnyCaseIsExplicit(t *testing.T) {
	m, path := openKeysEditor(t, "version = 1\n[keys]\nOPEN_SETTINGS = \"f3\"\n")
	cfg, _, err := config.Load(config.LoadOptions{Path: path})
	require.NoError(t, err)
	require.Equal(t, "f3", cfg.Keys.OpenSettings, "the decoder accepts the key in any case")
	m = setText(t, m, "keys.cycle_preview_mode", "alt+p")
	assert.Equal(t, "f3", fieldValue(t, m, "keys.open_settings"))
}
