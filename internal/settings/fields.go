package settings

import (
	"reflect"
	"strings"

	"github.com/fullerzz/rex-plugin-sesh/internal/config"
)

type field struct {
	key, label, help string
	original, value  any
	choices          []string
	// inherit, when set, derives the value of a setting the file leaves out
	// from the rest of the draft, until the user sets it.
	inherit func([]field) any
	// set marks a value the user entered, which is saved even when it
	// matches what inherit derives.
	set bool
}

// fieldsFromDocument lists the editable settings of doc, with the settings
// key following the preview key while the file leaves it out.
func fieldsFromDocument(doc *config.SettingsDocument) []field {
	fields := fieldsFromConfig(doc.Config)
	if !explicitSetting(doc.Explicit, "keys", "open_settings") {
		for i := range fields {
			if fields[i].key == "keys.open_settings" {
				fields[i].inherit = inheritedOpenSettingsKey
			}
		}
	}
	return fields
}

// explicitSetting reports whether the file sets table.key. It ignores case,
// as the config decoder does.
func explicitSetting(explicit map[string]any, table, key string) bool {
	for name, value := range explicit {
		section, _ := value.(map[string]any)
		if !strings.EqualFold(name, table) {
			continue
		}
		for name := range section {
			if strings.EqualFold(name, key) {
				return true
			}
		}
	}
	return false
}

// inheritedOpenSettingsKey is the key that opens settings while
// open_settings is unset: it moves off the preview key the draft holds.
func inheritedOpenSettingsKey(fields []field) any {
	preview := config.Default().Keys.CyclePreviewMode
	for _, f := range fields {
		if f.key == "keys.cycle_preview_mode" {
			preview, _ = f.value.(string)
		}
	}
	return config.OpenSettingsKey(nil, preview)
}

// syncInherited recomputes each inherited setting the user hasn't set, so
// its row shows the key that works after saving.
func (m Model) syncInherited() {
	for i := range m.fields {
		if f := &m.fields[i]; f.inherit != nil && !f.set {
			f.value = f.inherit(m.fields)
			f.original = f.value
		}
	}
}

// changed reports whether saving writes f: its value differs from the file,
// or the user set a value the file leaves to inherit.
func (f field) changed() bool {
	return f.set && f.inherit != nil || !reflect.DeepEqual(f.value, f.original)
}

func fieldsFromConfig(c config.Config) []field {
	fields := []field{
		{key: "picker.show_icons", label: "Show icons", help: "Display source icons in the session list.", value: c.TUI.ShowIcons},
		{key: "picker.show_path", label: "Show paths", help: "Show directory paths beside session names.", value: c.TUI.ShowPath},
		{key: "picker.show_preview", label: "Show preview", help: "Display the picker preview panel.", value: c.TUI.ShowPreview},
		{key: "picker.preview_mode", label: "Preview mode", help: "Command output or the current session pane.", value: c.TUI.PreviewMode, choices: []string{"command", "pane"}},
		{key: "picker.intro", label: "Launch animation", help: "How the picker opens; none opens it at once. Any key ends it.", value: c.TUI.Intro, choices: append([]string{config.IntroNone}, config.IntroNames()...)},
		{key: "picker.workspace_sort", label: "Session order", help: "Default ordering when the picker opens.", value: c.TUI.DefaultSort, choices: []string{"workspace", "recent", "agent"}},
		{key: "picker.prioritize_home", label: "Prioritize home", help: "Prioritize the home directory in the picker.", value: c.TUI.PrioritizeHome},
		{key: "picker.herdr_theme_inherit", label: "Inherit Herdr theme", help: "Take the native picker's colors from Herdr's theme file.", value: c.TUI.HerdrThemeInherit},
		{key: "picker.replace_worktree_icon", label: "Worktree icons", help: "Replace source icons for Git worktrees.", value: c.TUI.ReplaceWorktreeIcon},
		{key: "picker.show_last_workspace", label: "Last session", help: "Show the previous session in the picker footer.", value: c.TUI.ShowLastWorkspace},
		{key: "picker.show_last_workspace_path", label: "Last session path", help: "Show the previous session directory.", value: c.TUI.ShowLastWorkspacePath},
		{key: "picker.separator_aware", label: "Separator-aware search", help: "Treat path separators specially during matching.", value: c.SeparatorAware},
		{key: "picker.prompt", label: "Search prompt", help: "Empty uses the built-in picker prompt.", value: c.TUI.Prompt},
		{key: "picker.placeholder", label: "Search placeholder", help: "Empty uses the built-in search hint.", value: c.TUI.Placeholder},
		{key: "list.source_order", label: "Source order", help: "Sources in priority order; empty uses the built-in order.", value: c.SortOrder},
		{key: "list.blacklist", label: "Blacklist patterns", help: "Regular expressions used to exclude matching sessions.", value: c.Blacklist},
		{key: "list.cache", label: "Cache session lists", help: "Cache eligible list results for five seconds.", value: c.Cache},
		{key: "naming.path_components", label: "Path components", help: "Number of trailing path components used for names (at least 1).", value: c.DirLength},
		{key: "keys.cycle_preview_mode", label: "Cycle preview key", help: "Bubble Tea key name, e.g. ctrl+o; empty disables the binding.", value: c.Keys.CyclePreviewMode},
		{key: "keys.open_settings", label: "Settings key", help: "Bubble Tea key name, e.g. f2; empty disables the key, and the footer's settings link still works.", value: c.Keys.OpenSettings},
		{key: "workspace_defaults.startup", label: "Default startup", help: "Command for new workspaces. Saving does not execute it.", value: c.DefaultSessionConfig.StartupCommand},
		{key: "workspace_defaults.preview", label: "Default preview", help: "Preview command; {} is the selected path. Empty uses the built-in default.", value: c.DefaultSessionConfig.PreviewCommand},
	}
	for i := range fields {
		fields[i].original = fields[i].value
	}
	return fields
}
func (m Model) changes() map[string]any {
	out := map[string]any{}
	for _, f := range m.fields {
		if f.changed() {
			out[f.key] = f.value
		}
	}
	return out
}
