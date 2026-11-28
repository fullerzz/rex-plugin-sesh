package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/fullerzz/rex-plugin-sesh/internal/model"
	"github.com/fullerzz/rex-plugin-sesh/internal/rex"
	"github.com/fullerzz/rex-plugin-sesh/internal/sources"
	"github.com/fullerzz/rex-plugin-sesh/internal/state"
)

// last switches directly to the previous open session of the selected app.
func (a *App) last(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("last", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	var target switchTarget
	var actionSession state.Visit
	fs.StringVar(&actionSession.SessionID, "context-session", "", "the invoking terminal's session for app selection")
	fs.StringVar(&actionSession.Host, "context-host", "", "the Rex host holding the invoking terminal's session")
	var openerVisit state.Visit
	captured := fs.Bool("opener-history-stdin", false, "read the history captured with the action context from stdin")
	fs.StringVar(&target.client, "client", "", "the Rex app to switch, as a client ID or label")
	fs.StringVar(&target.opener, "opener", "", "the Rex app that opened the action, as a client ID")
	fs.StringVar(&openerVisit.SessionID, "opener-session", "", "the session shown to the app that opened the action")
	fs.StringVar(&openerVisit.Host, "opener-host", "", "the Rex host holding the opener session")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("last takes no positional arguments")
	}
	if openerVisit.Host != "" && openerVisit.SessionID == "" {
		return errors.New("--opener-host requires --opener-session")
	}
	if openerVisit.SessionID != "" && target.opener == "" {
		return errors.New("--opener-session requires --opener")
	}
	var before state.History
	if *captured {
		if a.In == nil {
			return errors.New("missing captured session history")
		}
		data, err := io.ReadAll(a.In)
		if err == nil {
			err = json.Unmarshal(data, &before)
		}
		if err != nil {
			return fmt.Errorf("read captured session history: %w", err)
		}
	} else {
		// CLI callers and older modules observe history before listing Rex sessions.
		var err error
		before, err = state.LoadHistory(stateDir())
		if err != nil {
			return fmt.Errorf("read session history: %w", err)
		}
	}
	// Only this machine is listed up front. A host is asked for its sessions
	// only when the history search reaches a visit on it, so a host that is
	// away cannot delay a switch between this machine's sessions.
	local, hosts := a.rexClients()
	src := sessionSource(os.Getenv("REX_BLOCK"), local, nil)
	_, _ = src.List(ctx)
	if src.err != nil {
		return fmt.Errorf("list Rex sessions: %w", src.err)
	}
	target.currentSessionID = src.current
	client := rex.NewClient()
	app, err := lastActionApp(ctx, client, target, actionSession)
	if err != nil {
		return err
	}
	target.app, target.client = app, app.ID
	key := historyKey(app)
	// Ask the hosts the search reaches in the captured history before taking
	// the lock, so a host that does not answer holds up no other switch for
	// this app. The search under the lock reuses their answers.
	stateOf := lazyVisitStates(ctx, src.rows, hosts)
	_, _ = previousVisit(before.Visits(key), lastOrigin(target, openerVisit), stateOf)
	// Serialize lookup, selection and recording with other switches for this app.
	unlock, err := state.LockSwitches(stateDir(), key, switchLockTimeout)
	if err != nil {
		return fmt.Errorf("lock session history: %w", err)
	}
	defer func() {
		if err := unlock(); err != nil {
			a.warnf("could not release the history lock: %v", err)
		}
	}()
	h, err := state.LoadHistory(stateDir())
	if err != nil {
		return fmt.Errorf("read session history: %w", err)
	}
	var origin state.Visit
	if h.Revision(key) == before.Revision(key) {
		origin = lastOrigin(target, openerVisit)
	}
	// With no reliable opener, previousVisit takes the newest recorded
	// visit as current and RecordSwitch retains it behind the destination.
	previous, status := previousVisit(h.Visits(key), origin, stateOf)
	switch status {
	case visitUnknown:
		return fmt.Errorf("previous session unavailable: host %q did not list its sessions", previous.Host)
	case visitClosed:
		return errors.New("no previous open session in this app's history")
	}
	if previous.Host != "" {
		host := rex.NewHostClient(previous.Host)
		remote, err := resolveHostClient(ctx, client, host, previous.Host, target)
		if err != nil {
			return err
		}
		local, err := client.AppClients(ctx, "")
		if err != nil {
			return err
		}
		if match, ok := uniqueLabel(local, remote.Label); !ok || match.ID != app.ID {
			return fmt.Errorf("previous session unavailable: cannot identify this app on host %q", previous.Host)
		}
		client, app = host, remote
	}
	if err := client.SelectSession(ctx, app.ID, previous.SessionID); err != nil {
		return err
	}
	a.recordSwitch(key, origin, previous, h.Revision(key))
	return nil
}

// lastOrigin is the session the switch leaves: the opener's session when the
// opener is the app being switched, else the session the app shows. It holds
// only while no other switch for the app was recorded since history was read.
func lastOrigin(target switchTarget, opener state.Visit) state.Visit {
	if opener.SessionID != "" && target.opener == target.app.ID {
		return opener
	}
	return state.Visit{SessionID: target.shownSessionID()}
}

// lazyVisitStates judges a visit on this machine against local, the sessions
// listed here. The first visit on a host lists that host's sessions, bounded
// by sources.HostTimeout, and later visits on it reuse that answer. A host
// that does not answer, or no hosts at all, leaves its visits unknown.
func lazyVisitStates(ctx context.Context, local []model.Session, hosts sources.RexHosts) func(state.Visit) visitState {
	localState := visitStates(local, nil)
	byHost := make(map[string]func(state.Visit) visitState)
	return func(v state.Visit) visitState {
		if v.Host == "" || hosts == nil {
			return localState(v)
		}
		judge, ok := byHost[v.Host]
		if !ok {
			judge = hostVisitStates(ctx, hosts.Host(v.Host))
			byHost[v.Host] = judge
		}
		return judge(v)
	}
}

func hostVisitStates(ctx context.Context, host sources.SessionLister) func(state.Visit) visitState {
	ctx, cancel := context.WithTimeout(ctx, sources.HostTimeout)
	defer cancel()
	sessions, err := host.Sessions(ctx, "")
	if err != nil {
		return func(state.Visit) visitState { return visitUnknown }
	}
	open := make(map[string]bool, len(sessions))
	for _, s := range sessions {
		open[s.ID] = true
	}
	return func(v state.Visit) visitState {
		if open[v.SessionID] {
			return visitOpen
		}
		return visitClosed
	}
}

// A CLI action identifies a terminal session, but its client is the command
// itself. Use the session only to select an app, never as a history origin.
func lastActionApp(ctx context.Context, client *rex.Client, target switchTarget, session state.Visit) (rex.AppClient, error) {
	if session.Host != "" && session.SessionID == "" {
		return rex.AppClient{}, errors.New("--context-host requires --context-session")
	}
	if session.SessionID != "" {
		target.currentSessionID = session.SessionID
		if session.Host != "" && target.client == "" && target.opener == "" && os.Getenv("REX_CLIENT") == "" {
			// Resolve on the session's own server, then match its app on
			// the config server by device label. IDs are server-local.
			apps, err := client.AppClients(ctx, "")
			if err != nil {
				return rex.AppClient{}, err
			}
			return matchHostApp(ctx, rex.NewHostClient(session.Host), apps, "the config server", target)
		}
	}
	return historyApp(ctx, client, target)
}
