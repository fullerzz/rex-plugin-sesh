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
	// only when the history search can reach a visit on it, so a host that is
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
	judge := newVisitJudge(src.rows, hosts)
	// Stop the host listings the search did not need, and wait for them, so
	// no rex child outlives this command.
	ctx, cancel := context.WithCancel(ctx)
	defer func() {
		cancel()
		judge.wait()
	}()
	// search finds the previous session in h. The opener's session is the
	// origin only while h is the history captured with it.
	search := func(h state.History) (origin, previous state.Visit, status visitState) {
		if h.Revision(key) == before.Revision(key) {
			origin = lastOrigin(target, openerVisit)
		}
		// With no reliable opener, previousVisit takes the newest recorded
		// visit as current and RecordSwitch retains it behind the destination.
		judge.ask(ctx, h.Visits(key), origin)
		previous, status = previousVisit(h.Visits(key), origin, judge.stateOf(ctx))
		return origin, previous, status
	}
	// Serialize lookup, selection and recording with other switches for this
	// app. Hosts are asked before the lock, so a host that does not answer
	// holds up no other switch.
	h, unlock, err := lockSettledHistory(key, search)
	if err != nil {
		return err
	}
	defer func() {
		if err := unlock(); err != nil {
			a.warnf("could not release the history lock: %v", err)
		}
	}()
	origin, previous, status := search(h)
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

// lockRounds bounds how often lockSettledHistory searches again after
// another switch for the app changed the history.
const lockRounds = 3

// lockSettledHistory searches the app's history on disk, which asks the
// hosts that search reaches, then takes the switch lock and reads the history
// again. If another switch was recorded in between, it releases the lock and
// repeats, so a search under the lock reuses every host answer it needs. After
// lockRounds rounds the search under the lock may still ask a host.
func lockSettledHistory(key string, search func(state.History) (state.Visit, state.Visit, visitState)) (state.History, func() error, error) {
	for round := 1; ; round++ {
		seen, err := state.LoadHistory(stateDir())
		if err != nil {
			return state.History{}, nil, fmt.Errorf("read session history: %w", err)
		}
		search(seen)
		unlock, err := state.LockSwitches(stateDir(), key, switchLockTimeout)
		if err != nil {
			return state.History{}, nil, fmt.Errorf("lock session history: %w", err)
		}
		h, err := state.LoadHistory(stateDir())
		if err != nil {
			return state.History{}, nil, errors.Join(fmt.Errorf("read session history: %w", err), unlock())
		}
		if h.Revision(key) == seen.Revision(key) || round == lockRounds {
			return h, unlock, nil
		}
		if err := unlock(); err != nil {
			return state.History{}, nil, fmt.Errorf("release session history lock: %w", err)
		}
	}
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

// visitJudge judges visits for last. A visit on this machine is judged
// against the sessions listed here. Each host is listed at most once, in the
// background and bounded by sources.HostTimeout. Judging a visit on a host
// waits for that host's answer. A host that does not answer, or no hosts at
// all, leaves its visits unknown.
type visitJudge struct {
	local  func(state.Visit) visitState
	hosts  sources.RexHosts
	byHost map[string]*hostAnswer
}

type hostAnswer struct {
	done chan struct{}
	open map[string]bool
	err  error
}

func newVisitJudge(local []model.Session, hosts sources.RexHosts) *visitJudge {
	return &visitJudge{local: visitStates(local, nil), hosts: hosts, byHost: make(map[string]*hostAnswer)}
}

// ask starts listing every host that previousVisit can reach in visits: each
// host with a visit newer than the first open visit on this machine other
// than current. The hosts answer in parallel, so several slow hosts cost one
// wait rather than one each.
func (j *visitJudge) ask(ctx context.Context, visits []state.Visit, current state.Visit) {
	if j.hosts == nil {
		return
	}
	if current.SessionID == "" && len(visits) > 0 {
		current = visits[0]
	}
	for _, v := range visits {
		switch {
		case v == current:
		case v.Host != "":
			j.answer(ctx, v.Host)
		case j.local(v) == visitOpen:
			return
		}
	}
}

func (j *visitJudge) answer(ctx context.Context, host string) *hostAnswer {
	if a, ok := j.byHost[host]; ok {
		return a
	}
	a := &hostAnswer{done: make(chan struct{})}
	j.byHost[host] = a
	lister := j.hosts.Host(host)
	go func() {
		defer close(a.done)
		ctx, cancel := context.WithTimeout(ctx, sources.HostTimeout)
		defer cancel()
		sessions, err := lister.Sessions(ctx, "")
		if err != nil {
			a.err = err
			return
		}
		a.open = make(map[string]bool, len(sessions))
		for _, s := range sessions {
			a.open[s.ID] = true
		}
	}()
	return a
}

// wait returns once every host listing has finished.
func (j *visitJudge) wait() {
	for _, a := range j.byHost {
		<-a.done
	}
}

// stateOf judges visits for previousVisit, starting with ctx any host
// listing ask did not.
func (j *visitJudge) stateOf(ctx context.Context) func(state.Visit) visitState {
	return func(v state.Visit) visitState {
		if v.Host == "" || j.hosts == nil {
			return j.local(v)
		}
		a := j.answer(ctx, v.Host)
		<-a.done
		switch {
		case a.err != nil:
			return visitUnknown
		case a.open[v.SessionID]:
			return visitOpen
		default:
			return visitClosed
		}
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
