package config

import (
	"slices"

	"github.com/fullerzz/rex-plugin-sesh/internal/model"
)

const (
	// Preview output is captured through sh rather than a TTY, so eza's
	// automatic modes must be forced on explicitly.
	DefaultPreviewCommand = "eza --icons=always --color=always -la {}"
	DefaultPreviewMode    = "command"
	// DefaultIntro is the launch animation the picker plays unless the config
	// names another, and IntroNone turns it off.
	DefaultIntro              = "reveal-unfold"
	IntroNone                 = "none"
	DefaultWorkspaceSort      = "workspace"
	DefaultLastWorkspaceLabel = "last"
)

type KeyConfig struct {
	CyclePreviewMode string
	OpenSettings     string
}

type Config struct {
	Keys                 KeyConfig            `toml:"-"`
	Cache                bool                 `toml:"cache"`
	StrictMode           bool                 `toml:"strict_mode"`
	ImportPaths          []string             `toml:"import"`
	DefaultSessionConfig DefaultSessionConfig `toml:"default_session"`
	Blacklist            []string             `toml:"blacklist"`
	SessionConfigs       []SessionConfig      `toml:"session"`
	SortOrder            []string             `toml:"sort_order"`
	WindowConfigs        []model.WindowConfig `toml:"window"`
	WildcardConfigs      []WildcardConfig     `toml:"wildcard"`
	DirLength            int                  `toml:"dir_length"`
	SeparatorAware       bool                 `toml:"separator_aware"`
	TUI                  TUIConfig            `toml:"tui"`
	History              HistoryConfig        `toml:"-"`
}

type HistoryConfig struct {
	LastWorkspaceLabel string
}

type DefaultSessionConfig struct {
	StartupCommand string `toml:"startup_command"`
	PreviewCommand string `toml:"preview_command"`
}

type SessionConfig struct {
	DefaultSessionConfig

	Name string `toml:"name"`
	// Machine is native-only; the legacy Sesh session schema has no equivalent.
	Machine             string   `toml:"-"`
	Path                string   `toml:"path"`
	DisableStartCommand *bool    `toml:"disable_startup_command"`
	Windows             []string `toml:"windows"`
}

type TUIConfig struct {
	ShowIcons bool `toml:"show_icons"`
	// ShowPath and ShowPreview are native-only; the legacy Sesh schema has no equivalents.
	ShowPath              bool   `toml:"-"`
	ShowPreview           bool   `toml:"-"`
	PreviewMode           string `toml:"-"`
	Intro                 string `toml:"-"`
	PrioritizeHome        bool   `toml:"-"`
	HerdrThemeInherit     bool   `toml:"herdr_theme_inherit"`
	ReplaceWorktreeIcon   bool   `toml:"replace_worktree_icon"`
	ShowLastWorkspace     bool   `toml:"show_last_workspace"`
	ShowLastWorkspacePath bool   `toml:"show_last_workspace_path"`
	Prompt                string `toml:"prompt"`
	Placeholder           string `toml:"placeholder"`
	DefaultSort           string `toml:"default_sort"`
}

type WildcardConfig struct {
	Pattern             string   `toml:"pattern"`
	StartupCommand      string   `toml:"startup_command"`
	DisableStartCommand bool     `toml:"disable_startup_command"`
	PreviewCommand      string   `toml:"preview_command"`
	Windows             []string `toml:"windows"`
}

// IntroNames lists the picker's launch animations, in the order the settings
// editor offers them. The picker's tests hold it to the intros it can play.
func IntroNames() []string {
	return []string{
		"reveal-unfold", "reveal-cascade",
		"glyph-decode", "glyph-shade", "glyph-compose",
		"border-trace", "border-corners",
		"custom-bloom", "custom-rim", "custom-haze",
		"motion-line",
	}
}

func Default() Config {
	return Config{
		Keys:                 KeyConfig{CyclePreviewMode: "ctrl+o", OpenSettings: "f2"},
		History:              HistoryConfig{LastWorkspaceLabel: DefaultLastWorkspaceLabel},
		DirLength:            1,
		SortOrder:            []string{"rex", "config", "zoxide", "dir"},
		DefaultSessionConfig: DefaultSessionConfig{PreviewCommand: DefaultPreviewCommand},
		TUI: TUIConfig{
			DefaultSort:           DefaultWorkspaceSort,
			ShowPath:              true,
			ShowPreview:           true,
			PreviewMode:           DefaultPreviewMode,
			Intro:                 DefaultIntro,
			PrioritizeHome:        true,
			HerdrThemeInherit:     true,
			ReplaceWorktreeIcon:   true,
			ShowLastWorkspace:     true,
			ShowLastWorkspacePath: true,
		},
	}
}

// MergeOrder returns the source order to merge sessions in. A herdr entry,
// from a config written for herdr-sesh, stands for the open Rex sessions.
func MergeOrder(order []string) []string {
	out := make([]string, 0, len(order))
	for _, name := range order {
		if name == "herdr" {
			name = "rex"
		}
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}
