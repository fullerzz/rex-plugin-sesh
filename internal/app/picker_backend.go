package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"sync"

	"github.com/fullerzz/rex-plugin-sesh/internal/config"
	"github.com/fullerzz/rex-plugin-sesh/internal/model"
	pickerpkg "github.com/fullerzz/rex-plugin-sesh/internal/picker"
	"github.com/fullerzz/rex-plugin-sesh/internal/rex"
	"github.com/fullerzz/rex-plugin-sesh/internal/settings"
)

// The native picker switches through the backend, so a refusal keeps it open.
var _ pickerpkg.Switcher = (*pickerBackend)(nil)

// pickerBackend serves the native picker.
type pickerBackend struct {
	app *App
	// ctx outlives each reload; display options keep it for later previews.
	ctx              context.Context
	cfg              config.Config
	activeConfigPath string
	target           switchTarget

	// lastStatuses is the previous RefreshAgentStatuses result.
	statusMu     sync.Mutex
	lastStatuses map[string]string
}

// Switch asks the Rex app to show s. The picker calls it on Enter and stays
// open with the error when it fails.
func (b *pickerBackend) Switch(ctx context.Context, s model.Session) error {
	return b.app.switchTo(ctx, b.target, s)
}

// collect lists the picker's rows. It reports an unavailable Rex as an error,
// which the picker shows, because the picker owns the screen.
func (b *pickerBackend) collect(ctx context.Context, cfg config.Config) (collection, error) {
	col, err := b.app.collectPicker(ctx, cfg)
	if err == nil && col.RexErr != nil {
		err = fmt.Errorf("list Rex sessions: %w", col.RexErr)
	}
	return col, err
}

func (b *pickerBackend) CloseWorkspace(ctx context.Context, s model.Session) error {
	if s.Source != "rex" || s.SessionID == "" || s.Attached {
		return fmt.Errorf("cannot close %q", s.DisplayName())
	}
	client := rex.NewHostClient(s.Machine)
	if s.Machine == "" {
		session, block := os.Getenv("REX_SESSION"), os.Getenv("REX_BLOCK")
		if s.SessionID == session || s.SessionID == b.target.currentSessionID {
			return errors.New("cannot close the session running the picker")
		}
		if block != "" || session != "" || b.target.opener != "" || os.Getenv("REX_SERVER") != "" {
			current, err := client.CallerSession(ctx, block)
			if err != nil {
				return err
			}
			if s.SessionID == current {
				return errors.New("cannot close the session running the picker")
			}
		}
	}
	if err := client.CloseSession(ctx, s.SessionID); err != nil {
		return err
	}
	if err := invalidateSessionCache(); err != nil {
		b.app.warnf("%v", err)
	}
	if s.Machine == "" {
		// A failed switch may have left this session cached for a retry.
		b.app.openedMu.Lock()
		maps.DeleteFunc(b.app.opened, func(_ string, id string) bool { return id == s.SessionID })
		b.app.openedMu.Unlock()
	}
	return nil
}

func (b *pickerBackend) ReloadPicker(ctx context.Context) (pickerpkg.ReloadResult, error) {
	col, err := b.collect(ctx, b.cfg)
	if err != nil {
		return pickerpkg.ReloadResult{}, err
	}
	return b.reloadResult(col), nil
}

// reloadResult is col's rows with the history the picker shows for them.
func (b *pickerBackend) reloadResult(col collection) pickerpkg.ReloadResult {
	result := pickerHistory(historyKey(b.target.app), b.target.shownSessionID(), col)
	result.Sessions = col.Sessions
	return result
}

// withHistory adds the history the picker shows for col's rows to opts.
func (b *pickerBackend) withHistory(opts pickerpkg.DisplayOptions, col collection) pickerpkg.DisplayOptions {
	history := pickerHistory(historyKey(b.target.app), b.target.shownSessionID(), col)
	opts.RecentSessionIDs = history.RecentSessionIDs
	opts.LastSessionID = history.LastSessionID
	opts.LastSessionUnknown = history.LastSessionUnknown
	opts.RexSessions = history.RexSessions
	return opts
}

// RefreshAgentStatuses maps each Rex session, on this machine and every host,
// by its Session.Ref, to the most urgent state its programs report. The picker calls it
// every second, and clears the status of a session missing from the map. So
// while any host fails to answer, sessions missing from this refresh keep
// their last status.
func (b *pickerBackend) RefreshAgentStatuses() (map[string]string, error) {
	src := b.app.rexSource("")
	sessions, _ := src.List(b.ctx)
	if src.err != nil {
		return nil, src.err
	}
	statuses := make(map[string]string, len(sessions.Directory))
	for _, s := range sessions.Ordered() {
		statuses[s.Ref()] = s.AgentStatus
	}
	b.statusMu.Lock()
	defer b.statusMu.Unlock()
	if len(src.hostWarnings) > 0 {
		for ref, status := range b.lastStatuses {
			if _, ok := statuses[ref]; !ok {
				statuses[ref] = status
			}
		}
	}
	b.lastStatuses = statuses
	return statuses, nil
}

func (b *pickerBackend) OpenSettings() (settings.Model, error) {
	return settings.Open(config.LoadOptions{Path: b.activeConfigPath, Warn: b.app.Err}, b.app.settingsSaved)
}

func (b *pickerBackend) ReloadSettings(ctx context.Context, saved settings.Result) (pickerpkg.DisplayOptions, pickerpkg.ReloadResult, error) {
	// The editor already saved this file, even if applying it fails.
	b.activeConfigPath = saved.Path
	cfg, _, err := config.Load(config.LoadOptions{Path: saved.Path, Warn: b.app.Err})
	if err != nil {
		return pickerpkg.DisplayOptions{}, pickerpkg.ReloadResult{}, err
	}
	col, err := b.collect(ctx, cfg)
	if err != nil {
		return pickerpkg.DisplayOptions{}, pickerpkg.ReloadResult{}, err
	}
	b.cfg = cfg
	return b.displayOptions(cfg), b.reloadResult(col), nil
}

// displayOptions binds the picker's long-lived context, not a reload's.
func (b *pickerBackend) displayOptions(cfg config.Config) pickerpkg.DisplayOptions {
	return pickerOptionsFromConfig(b.ctx, b.app.Out, cfg)
}
