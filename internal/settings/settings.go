// Package settings provides a standalone or embedded Bubble Tea config editor.
package settings

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"bloomfx.dev/bloom"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fullerzz/rex-plugin-sesh/internal/config"
	"github.com/fullerzz/rex-plugin-sesh/internal/uitheme"
)

type Result struct {
	Path  string
	Saved bool
}
type DoneMsg struct{ Result Result }
type savedMsg struct {
	doc     *config.SettingsDocument
	err     error
	warning string
}
type reloadedMsg struct {
	model Model
	err   error
}
type mode int

const (
	form mode = iota
	editing
	array
	arrayEditing
	review
	saving
	discard
	migration
	reloadConfirm
)

type Model struct {
	doc                           *config.SettingsDocument
	migration                     *config.Migration
	opts                          config.LoadOptions
	onSaved                       func(string) error
	fields                        []field
	cursor, width, height, offset int
	input                         textinput.Model
	area                          textarea.Model
	list                          []string
	listCursor                    int
	listAdding                    bool
	mode, back                    mode
	problem                       string
	conflict                      bool
	status                        string
	result                        Result
	palette                       uitheme.Palette
	// ui and focus are shared by every copy of the model, as bloom's root
	// keeps a pointer to the focus.
	ui    *bloom.Root
	focus *bloom.Focus
}

// Open does not write; legacy conversion remains a separate confirmed operation.
func Open(opts config.LoadOptions, onSaved func(string) error) (Model, error) {
	doc, err := config.OpenSettings(opts)
	if err == nil {
		uitheme.DetectHostAppearance()
		m := newModel(doc)
		m.opts = opts
		m.onSaved = onSaved
		return m, nil
	}
	if !errors.Is(err, config.ErrSettingsLegacy) {
		return Model{}, err
	}
	conversion, err := config.PrepareMigration(opts, config.PluginConfigDir(opts))
	if err != nil {
		return Model{}, err
	}
	m := newModel(nil)
	m.mode = migration
	m.migration = conversion
	m.opts = opts
	m.onSaved = onSaved
	// Update focuses a dialog as it opens; this one opens before any update.
	m.refocus()
	return m, nil
}

func Run(ctx context.Context, out io.Writer, doc *config.SettingsDocument) error {
	_, err := RunModel(ctx, out, newModel(doc))
	return err
}

func RunModel(ctx context.Context, out io.Writer, m Model) (Result, error) {
	final, err := tea.NewProgram(standalone{m}, tea.WithContext(ctx), tea.WithOutput(out)).Run()
	if err != nil {
		return Result{}, err
	}
	return final.(standalone).result, nil
}

type standalone struct{ Model }

func (s standalone) Update(msg tea.Msg) (tea.Model, tea.Cmd) { //nolint:ireturn // Bubble Tea model contract.
	if done, ok := msg.(DoneMsg); ok {
		s.result = done.Result
		return s, tea.Quit
	}
	next, cmd := s.Model.Update(msg)
	s.Model = next.(Model)
	return s, cmd
}

func newModel(doc *config.SettingsDocument) Model {
	cfg := config.Default()
	fields := fieldsFromConfig(cfg)
	if doc != nil {
		cfg = doc.Config
		fields = fieldsFromDocument(doc)
	}
	m := Model{doc: doc, fields: fields, width: 90, height: 28, palette: uitheme.Resolve(cfg.TUI.HerdrThemeInherit), focus: &bloom.Focus{}}
	m.ui = bloom.New(bloom.WithFocus(m.focus))
	m.input = textinput.New()
	m.input.CharLimit = 0
	m.input.SetVirtualCursor(false)
	m.area = textarea.New()
	m.area.SetVirtualCursor(false)
	m.area.CharLimit = 0
	m.area.ShowLineNumbers = false
	m.area.Prompt = "│ "
	if doc != nil {
		m.result.Path = doc.SelectedPath
	}
	m = m.styleInputs()
	return m
}

func (m Model) styleInputs() Model {
	styles := m.input.Styles()
	styles.Focused.Prompt = lipgloss.NewStyle().Foreground(m.palette.Accent).Bold(true)
	styles.Focused.Text = lipgloss.NewStyle().Foreground(m.palette.Text)
	styles.Cursor.Color = m.palette.Accent
	m.input.SetStyles(styles)
	stylesArea := m.area.Styles()
	stylesArea.Focused.Text = lipgloss.NewStyle().Foreground(m.palette.Text)
	stylesArea.Focused.Prompt = lipgloss.NewStyle().Foreground(m.palette.Accent)
	stylesArea.Focused.CursorLine = lipgloss.NewStyle()
	stylesArea.Cursor.Color = m.palette.Accent
	m.area.SetStyles(stylesArea)
	return m
}

func (m Model) Init() tea.Cmd { return nil }
func (m Model) finish() (tea.Model, tea.Cmd) { //nolint:ireturn // Bubble Tea model contract.
	result := m.result
	return m, func() tea.Msg { return DoneMsg{Result: result} }
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) { //nolint:ireturn // Bubble Tea model contract.
	uiCmd := m.ui.Update(msg)
	before := m.top()
	next, cmd := m.update(msg)
	if model, ok := next.(Model); ok && model.top() != before {
		model.refocus()
	}
	return next, tea.Batch(uiCmd, cmd)
}

func (m Model) update(msg tea.Msg) (tea.Model, tea.Cmd) { //nolint:ireturn // Bubble Tea model contract.
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.offset = 0
		m.input.SetWidth(max(1, m.dialogInner()-len(m.input.Prompt)-1))
		m.area.SetWidth(m.dialogInner())
		m.area.SetHeight(max(3, min(8, m.height-16)))
		return m, nil
	case rowMsg, itemMsg, wheelMsg, scrollMsg:
		return m.pointer(msg)
	case buttonMsg:
		if msg.screen != m.top() {
			return m, nil
		}
		return m.update(msg.key)
	case savedMsg:
		return m.saved(msg)
	case reloadedMsg:
		if msg.err != nil {
			m.mode = m.back
			m.problem = msg.err.Error()
			return m, nil
		}
		next := msg.model
		next.width, next.height = m.width, m.height
		next.result.Saved = m.result.Saved
		return next.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
	case tea.KeyPressMsg:
		if m.mode == saving {
			return m, nil
		}
		if press, ok := m.buttonKey(msg.String()); ok {
			if press != nil {
				return m.update(*press)
			}
			return m, nil
		}
		if m.problem != "" {
			return m.problemKey(msg.String())
		}
		if m.mode == discard || m.mode == reloadConfirm {
			return m.confirmKey(msg.String())
		}
		if msg.String() == "ctrl+c" {
			return m.requestExit()
		}
		if m.width < minWidth || m.height < minHeight {
			if msg.String() == "esc" || msg.String() == "q" {
				return m.requestExit()
			}
			return m, nil
		}
		return m.key(msg)
	default:
		var cmd tea.Cmd
		if m.mode == editing || m.mode == arrayEditing {
			if _, numeric := m.fields[m.cursor].value.(int); numeric && m.mode == editing {
				m.input, cmd = m.input.Update(msg)
			} else {
				if paste, ok := msg.(tea.PasteMsg); ok {
					msg = tea.PasteMsg{Content: encodeEditorText(paste.Content)}
				}
				m.area, cmd = m.area.Update(msg)
			}
		}
		return m, cmd
	}
}

func (m Model) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) { //nolint:ireturn // Bubble Tea model contract.
	key := msg.String()
	switch m.mode {
	case editing, arrayEditing:
		return m.editKey(msg)
	case array:
		return m.arrayKey(key)
	case review:
		switch key {
		case "esc", "n":
			m.mode = form
		case "y":
			return m.save(false)
		case "up", "k":
			m = m.scroll(-1)
		case "down", "j":
			m = m.scroll(1)
		}
	case migration:
		switch key {
		case "y":
			return m.save(true)
		case "esc", "n", "q":
			return m.finish()
		case "up":
			m = m.scroll(-1)
		case "down":
			m = m.scroll(1)
		}
	case form:
		switch key {
		case "esc", "q":
			return m.requestExit()
		case "up", "k", "shift+tab":
			m.cursor = (m.cursor + len(m.fields) - 1) % len(m.fields)
		case "down", "j", "tab":
			m.cursor = (m.cursor + 1) % len(m.fields)
		case "enter", "space", "right", "left":
			return m.editField(key)
		case "ctrl+r":
			m.fields[m.cursor].value = m.fields[m.cursor].original
			m.fields[m.cursor].set = false
			m.syncInherited()
			m.status = "Reverted selected setting."
		case "ctrl+s":
			if len(m.changes()) == 0 && !m.doc.Missing {
				m.status = "No changes to save."
				break
			}
			if _, err := m.doc.Preview(m.changes()); err != nil {
				m.problem = err.Error()
				break
			}
			m.mode = review
			m.offset = 0
			m.status = ""
		}
	}
	return m, nil
}

func (m Model) requestExit() (tea.Model, tea.Cmd) { //nolint:ireturn // Bubble Tea model contract.
	if len(m.changes()) > 0 || m.mode == editing || m.mode == array || m.mode == arrayEditing {
		m.back = m.mode
		m.mode = discard
		return m, nil
	}
	return m.finish()
}

func (m Model) confirmKey(key string) (tea.Model, tea.Cmd) { //nolint:ireturn // Bubble Tea model contract.
	switch key {
	case "y":
		if m.mode == discard {
			return m.finish()
		}
		opts := m.opts
		if m.doc != nil {
			opts.Path = m.doc.SelectedPath
		}
		onSaved := m.onSaved
		m.mode = saving
		return m, func() tea.Msg { next, err := Open(opts, onSaved); return reloadedMsg{model: next, err: err} }
	case "n", "esc":
		m.mode = m.back
	}
	return m, nil
}

func (m Model) problemKey(key string) (tea.Model, tea.Cmd) { //nolint:ireturn // Bubble Tea model contract.
	switch key {
	case "esc", "enter":
		m.problem = ""
		m.conflict = false
		m.offset = 0
	case "up", "k":
		m = m.scroll(-1)
	case "down", "j":
		m = m.scroll(1)
	case "r":
		if m.conflict {
			m.problem = ""
			m.conflict = false
			m.back = m.mode
			m.mode = reloadConfirm
		}
	}
	return m, nil
}

func (m Model) editField(key string) (tea.Model, tea.Cmd) { //nolint:ireturn // Bubble Tea model contract.
	f := &m.fields[m.cursor]
	m.status = ""
	m.offset = 0
	if b, ok := f.value.(bool); ok {
		f.value = !b
		return m, nil
	}
	if len(f.choices) > 0 {
		delta := 1
		if key == "left" {
			delta = -1
		}
		for i, v := range f.choices {
			if v == f.value {
				f.value = f.choices[(i+len(f.choices)+delta)%len(f.choices)]
				break
			}
		}
		return m, nil
	}
	if values, ok := f.value.([]string); ok {
		m.list = slices.Clone(values)
		m.listCursor = 0
		m.mode = array
		return m, nil
	}
	m.mode = editing
	if _, ok := f.value.(int); ok {
		m.input.SetValue(fmt.Sprint(f.value))
		return m, m.input.Focus()
	}
	return m.openArea(fmt.Sprint(f.value))
}

func (m Model) editKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) { //nolint:ireturn // Bubble Tea model contract.
	key := msg.String()
	if key == "esc" {
		if m.mode == arrayEditing {
			m.mode = array
		} else {
			m.mode = form
		}
		m.input.Blur()
		m.area.Blur()
		return m, nil
	}
	_, numeric := m.fields[m.cursor].value.(int)
	if key == "ctrl+s" || (numeric && key == "enter") {
		if m.mode == arrayEditing {
			value := decodeEditorText(m.area.Value())
			if m.listAdding {
				m.list = append(m.list, value)
				m.listCursor = len(m.list) - 1
			} else {
				m.list[m.listCursor] = value
			}
			m.mode = array
			m.area.Blur()
			return m, nil
		}
		var value any = decodeEditorText(m.area.Value())
		if numeric {
			number, err := strconv.Atoi(m.input.Value())
			if err != nil || number < 1 {
				m.problem = "Enter a whole number of at least 1."
				return m, nil
			}
			value = number
		}
		if err := m.validateField(value); err != nil {
			m.problem = err.Error()
			return m, nil
		}
		m.fields[m.cursor].value = value
		m.fields[m.cursor].set = true
		m.syncInherited()
		m.mode = form
		m.area.Blur()
		m.input.Blur()
		return m, nil
	}
	var cmd tea.Cmd
	if numeric && m.mode == editing {
		m.input, cmd = m.input.Update(msg)
	} else {
		m.area, cmd = m.area.Update(msg)
	}
	return m, cmd
}

// openArea focuses the text editor on value, with its cursor at the end in
// view. The textarea scrolls to its cursor only once Update has filled its
// viewport, which SetValue does not do.
func (m Model) openArea(value string) (tea.Model, tea.Cmd) { //nolint:ireturn // Bubble Tea model contract.
	m.area.SetValue(encodeEditorText(value))
	cmd := m.area.Focus()
	m.area, _ = m.area.Update(nil)
	return m, cmd
}

func (m Model) validateField(value any) error {
	changes := m.changes()
	changes[m.fields[m.cursor].key] = value
	_, err := m.doc.Preview(changes)
	return err
}

func (m Model) arrayKey(key string) (tea.Model, tea.Cmd) { //nolint:ireturn // Bubble Tea model contract.
	switch key {
	case "esc":
		m.mode = form
	case "up":
		m.listCursor = max(0, m.listCursor-1)
	case "down":
		m.listCursor = min(max(0, len(m.list)-1), m.listCursor+1)
	case "ctrl+up":
		if m.listCursor > 0 {
			m.list[m.listCursor], m.list[m.listCursor-1] = m.list[m.listCursor-1], m.list[m.listCursor]
			m.listCursor--
		}
	case "ctrl+down":
		if m.listCursor+1 < len(m.list) {
			m.list[m.listCursor], m.list[m.listCursor+1] = m.list[m.listCursor+1], m.list[m.listCursor]
			m.listCursor++
		}
	case "d", "delete":
		if len(m.list) > 0 {
			m.list = slices.Delete(m.list, m.listCursor, m.listCursor+1)
			m.listCursor = min(m.listCursor, max(0, len(m.list)-1))
		}
	case "a", "enter", "e":
		if key != "a" && len(m.list) == 0 {
			return m, nil
		}
		m.listAdding = key == "a"
		value := ""
		if !m.listAdding {
			value = m.list[m.listCursor]
		}
		m.mode = arrayEditing
		return m.openArea(value)
	case "ctrl+s":
		// An empty list reuses an empty original so unset (nil) and [] stay
		// unchanged; clearing a non-empty list saves an explicit [].
		value := slices.Clone(m.list)
		if len(value) == 0 {
			if original, _ := m.fields[m.cursor].original.([]string); len(original) == 0 {
				value = original
			} else {
				value = []string{}
			}
		}
		if err := m.validateField(value); err != nil {
			m.problem = err.Error()
			return m, nil
		}
		m.fields[m.cursor].value = value
		m.mode = form
	}
	return m, nil
}

func (m Model) save(convert bool) (tea.Model, tea.Cmd) { //nolint:ireturn // Bubble Tea model contract.
	m.mode = saving
	m.status = ""
	m.problem = ""
	changes := m.changes()
	onSaved := m.onSaved
	if convert {
		conversion := m.migration
		return m, func() tea.Msg {
			if err := conversion.Save(); err != nil {
				return savedMsg{err: err}
			}
			doc, err := config.OpenSettings(config.LoadOptions{Path: conversion.NativePath})
			result := savedMsg{doc: doc, err: err}
			if err == nil && onSaved != nil {
				if err := onSaved(doc.Path); err != nil {
					result.warning = err.Error()
				}
			}
			return result
		}
	}
	// Save a copy: the render goroutine continues to read the old baseline.
	doc := *m.doc
	return m, func() tea.Msg {
		err := doc.Save(changes)
		result := savedMsg{doc: &doc, err: err}
		if err == nil && onSaved != nil {
			if err := onSaved(doc.Path); err != nil {
				result.warning = err.Error()
			}
		}
		return result
	}
}

func (m Model) saved(msg savedMsg) (tea.Model, tea.Cmd) { //nolint:ireturn // Bubble Tea model contract.
	if msg.err != nil {
		m.mode = review
		if m.migration != nil {
			m.mode = migration
		}
		m.problem = msg.err.Error()
		m.conflict = errors.Is(msg.err, config.ErrSettingsConflict)
		m.offset = 0
		return m, nil
	}
	oldMigration := m.migration
	m.doc = msg.doc
	m.migration = nil
	m.fields = fieldsFromDocument(msg.doc)
	m.mode = form
	m.result = Result{Path: msg.doc.SelectedPath, Saved: true}
	m.opts.Path = msg.doc.SelectedPath
	m.palette = uitheme.Resolve(msg.doc.Config.TUI.HerdrThemeInherit)
	m = m.styleInputs()
	m.status = "Saved. Settings apply when you return to the picker."
	if oldMigration != nil {
		m.problem = "Migration complete. Legacy files were preserved.\nFor future launches, use --config " + msg.doc.SelectedPath + " or set REX_SESH_CONFIG=" + strconv.Quote(msg.doc.SelectedPath) + " if your current override still selects " + oldMigration.LegacyPath + "."
	}
	if msg.warning != "" {
		m.problem = "Config saved, but cache invalidation failed:\n" + msg.warning
	}
	return m, nil
}

// Escape control characters from paths, errors and labels before styling them.
func safe(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) && r != '\n' {
			fmt.Fprintf(&b, "\\u%04x", r)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
func display(v any) string {
	if b, ok := v.(bool); ok {
		if b {
			return "on"
		}
		return "off"
	}
	if s, ok := v.(string); ok {
		return strconv.Quote(s)
	}
	if list, ok := v.([]string); ok {
		values := make([]string, len(list))
		for i, s := range list {
			values[i] = strconv.Quote(s)
		}
		return "[" + strings.Join(values, ", ") + "]"
	}
	return fmt.Sprint(v)
}

// Textarea sanitizes literal tabs. Keep them editable without losing their
// distinction from spaces or a literal backslash followed by t.
func encodeEditorText(s string) string {
	return strings.NewReplacer("\\", "\\\\", "\t", "\\t").Replace(s)
}

func decodeEditorText(s string) string {
	return strings.NewReplacer("\\\\", "\\", "\\t", "\t").Replace(s)
}
func group(key string) string {
	prefix, _, _ := strings.Cut(key, ".")
	return map[string]string{"picker": "Picker", "list": "Lists", "naming": "Naming", "keys": "Keys", "workspace_defaults": "Workspace Defaults"}[prefix]
}
