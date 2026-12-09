package settings

import (
	"fmt"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// minWidth and minHeight are the smallest window the form is drawn in.
const minWidth, minHeight = 60, 18

// The IDs of the nodes that take focus or clicks.
var (
	listID   = bloom.NewID("settings")
	editorID = bloom.NewID("editor")
	rowIDs   = bloom.NewID("row")
	itemIDs  = bloom.NewID("item")

	// Buttons are named by the box they are in, as boxes drawn together can
	// share a key, such as esc.
	formButtons    = bloom.NewID("form")
	editorButtons  = bloom.NewID("editor-buttons")
	listButtons    = bloom.NewID("list")
	dialogButtonID = bloom.NewID("dialog")
	problemButtons = bloom.NewID("problem")
)

// button is a control that sends key when pressed, so a click and its
// shortcut take the same path through Update.
type button struct {
	box   bloom.ID
	label string
	key   tea.KeyPressMsg
}

func (b button) id() bloom.ID { return b.box.Sub(b.key.String()) }

func keyOf(code rune, mod tea.KeyMod) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code, Mod: mod}
}

var (
	keyEsc    = keyOf(tea.KeyEscape, 0)
	keySave   = keyOf('s', tea.ModCtrl)
	keyRevert = keyOf('r', tea.ModCtrl)
	keyYes    = keyOf('y', 0)
	keyNo     = keyOf('n', 0)
)

// dialogButtons are the buttons of the dialog on top, which tab, the arrows
// and enter reach from the keyboard. The first is focused when it opens.
func (m Model) dialogButtons() []button {
	if m.problem != "" {
		return m.messageButtons()
	}
	return m.modeButtons()
}

// messageButtons are the buttons of the message shown after an error.
func (m Model) messageButtons() []button {
	buttons := []button{{problemButtons, "OK", keyEsc}}
	if m.conflict {
		buttons = append(buttons, button{problemButtons, "Reload file", keyOf('r', 0)})
	}
	return buttons
}

// modeButtons are the buttons of the mode's own dialog, which stays beneath
// a message.
func (m Model) modeButtons() []button {
	switch m.mode {
	case review:
		return []button{{dialogButtonID, "Save", keyYes}, {dialogButtonID, "Keep editing", keyNo}}
	case discard:
		return []button{{dialogButtonID, "Keep editing", keyNo}, {dialogButtonID, "Discard", keyYes}}
	case reloadConfirm:
		return []button{{dialogButtonID, "Keep editing", keyNo}, {dialogButtonID, "Reload", keyYes}}
	case migration:
		return []button{{dialogButtonID, "Cancel", keyNo}, {dialogButtonID, "Migrate", keyYes}}
	}
	return nil
}

// top names what has the keyboard: a message, or the mode's screen.
func (m Model) top() string {
	if m.problem != "" {
		return "problem"
	}
	return fmt.Sprint(m.mode)
}

// refocus focuses what a newly opened screen starts on.
func (m Model) refocus() {
	if buttons := m.dialogButtons(); len(buttons) > 0 {
		m.focus.Set(buttons[0].id())
		return
	}
	if m.mode == editing || m.mode == arrayEditing {
		m.focus.Set(editorID)
		return
	}
	m.focus.Clear()
}

// buttonKey moves focus between a dialog's buttons, or gives the key of the
// focused one to press, and reports whether it took the key.
func (m Model) buttonKey(key string) (*tea.KeyPressMsg, bool) {
	buttons := m.dialogButtons()
	if len(buttons) == 0 {
		return nil, false
	}
	current := 0
	for i, b := range buttons {
		if m.focus.Is(b.id()) {
			current = i
		}
	}
	switch key {
	case "tab", "right":
		m.focus.Set(buttons[(current+1)%len(buttons)].id())
	case "shift+tab", "left":
		m.focus.Set(buttons[(current+len(buttons)-1)%len(buttons)].id())
	case "enter", "space":
		return &buttons[current].key, true
	default:
		return nil, false
	}
	return nil, true
}

// rowMsg is a click on field i of the form.
type rowMsg struct{ index int }

// itemMsg is a click on item i of a list being edited.
type itemMsg struct{ index int }

// buttonMsg is a click on a button drawn while screen was on top. It
// presses key only if that screen still is, so a click that arrives after
// another dialog opened cannot answer that dialog.
type buttonMsg struct {
	screen string
	key    tea.KeyPressMsg
}

// wheelMsg moves the form's selection by delta rows.
type wheelMsg struct{ delta int }

// scrollMsg scrolls the text of the dialog on top by delta rows.
type scrollMsg struct{ delta int }

// pointer applies a click or wheel turn that a handler sent.
func (m Model) pointer(msg tea.Msg) (Model, tea.Cmd) {
	if scroll, ok := msg.(scrollMsg); ok {
		return m.scroll(scroll.delta), nil
	}
	if m.problem != "" {
		return m, nil
	}
	switch msg := msg.(type) {
	case rowMsg:
		if m.mode == form && msg.index < len(m.fields) {
			m.cursor = msg.index
			next, cmd := m.editField("enter")
			return next.(Model), cmd
		}
	case itemMsg:
		if m.mode == array && msg.index < len(m.list) {
			m.listCursor = msg.index
		}
	case wheelMsg:
		if m.mode == form {
			m.cursor = min(max(0, m.cursor+msg.delta), len(m.fields)-1)
		}
	}
	return m, nil
}

func send(msg tea.Msg) func() tea.Cmd { return on.Msg(msg) }

func (m Model) styles() (heading, muted, text, accent lipgloss.Style) {
	return lipgloss.NewStyle().Foreground(m.palette.Violet).Bold(true),
		lipgloss.NewStyle().Foreground(m.palette.Muted),
		lipgloss.NewStyle().Foreground(m.palette.Text),
		lipgloss.NewStyle().Foreground(m.palette.Accent).Bold(true)
}

// button draws b. A dialog's or a message's button takes focus, which tab
// and the arrows move; the others are pressed by a click or their key alone.
func (m Model) button(b button) bloom.TextNode {
	style := lipgloss.NewStyle().Foreground(m.palette.Text)
	node := bloom.Text(" " + b.label + " " + b.key.String() + " ")
	if b.box == dialogButtonID || b.box == problemButtons {
		if m.focus.Is(b.id()) {
			style = lipgloss.NewStyle().Foreground(m.palette.Accent).Bold(true).Reverse(true)
		}
		node = node.Focusable()
	}
	// Each label carries its own spaces, so buttons sit side by side.
	return node.Style(style).HoverStyle(style.Foreground(m.palette.Accent)).
		NoWrap().ID(b.id()).On(on.Press(send(buttonMsg{screen: m.top(), key: b.key})))
}

func (m Model) buttonRow(buttons []button) bloom.FlexNode {
	children := make([]bloom.Child, 0, 1+len(buttons))
	children = append(children, bloom.Space())
	for _, b := range buttons {
		children = append(children, m.button(b))
	}
	return bloom.Row(children...)
}

// dialogWidth is the outer width of a dialog, and dialogInner the width of
// its text.
func (m Model) dialogWidth() int { return max(1, min(m.width-2, 80)) }
func (m Model) dialogInner() int { return max(1, m.dialogWidth()-6) }

// bodyRows is how many rows of text a dialog shows before it scrolls.
func (m Model) bodyRows() int { return max(1, m.height-12) }

func (m Model) wrapTo(s string, width int) []string {
	return strings.Split(ansi.Hardwrap(s, max(1, width), true), "\n")
}

// scrolled shows lines from the offset that up, down and the wheel move,
// clamped to what fits, and says where it is when they don't all fit.
func (m Model) scrolled(lines []string) bloom.FlexNode {
	rows := min(len(lines), m.bodyRows())
	start := min(m.offset, max(0, len(lines)-rows))
	text := bloom.Scroll(bloom.Text(strings.Join(lines, "\n")).NoWrap(), start).
		On(on.Scroll(func(_, dy int) tea.Cmd {
			if dy == 0 {
				return nil
			}
			return func() tea.Msg { return scrollMsg{delta: dy} }
		}))
	children := []bloom.Child{bloom.Fixed(rows, text)}
	if rows < len(lines) {
		_, muted, _, _ := m.styles()
		where := fmt.Sprintf("↑/↓ scroll · lines %d–%d of %d", start+1, start+rows, len(lines))
		children = append(children, bloom.Text(where).Style(muted).Truncate())
	}
	return bloom.Column(children...)
}

// scrollLines are the lines of the dialog on top that scroll, if it has any.
func (m Model) scrollLines() []string {
	width := m.dialogInner()
	if m.width < minWidth || m.height < minHeight {
		width = m.width
	}
	switch {
	case m.problem != "":
		return m.problemLines(width)
	case m.mode == review:
		return m.reviewLines()
	case m.mode == migration:
		return m.migrationLines()
	}
	return nil
}

// scroll moves the dialog's text by delta rows, no further than its end.
func (m Model) scroll(delta int) Model {
	m.offset = min(max(0, m.offset+delta), max(0, len(m.scrollLines())-m.bodyRows()))
	return m
}

// dialog is a modal box over the form. dismiss, when set, is the key a click
// outside it sends.
func (m Model) dialog(border lipgloss.Style, title string, body []bloom.Child, buttons []button, dismiss *tea.KeyPressMsg) bloom.LayerNode {
	_, _, _, accent := m.styles()
	children := append([]bloom.Child{bloom.Text(safe(title)).Style(accent).Truncate()}, body...)
	if len(buttons) > 0 {
		children = append(children, m.buttonRow(buttons))
	}
	layer := bloom.Layer(bloom.Box(border, bloom.Column(children...).Gap(1))).
		Size(m.dialogWidth(), 0).Margin(1).Modal()
	if dismiss != nil {
		layer = layer.On(on.ClickOutside(send(buttonMsg{screen: m.top(), key: *dismiss})))
	}
	return layer
}

// border is a dialog's box; warn marks one that asks before losing work or
// reports a problem.
func (m Model) border(warn bool) lipgloss.Style {
	color := m.palette.Accent
	if warn {
		color = m.palette.Warning
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(color).Padding(1, 2)
}

func (m Model) layout() bloom.OverlayNode {
	if m.width < minWidth || m.height < minHeight {
		return bloom.Overlay(m.compact())
	}
	layers := m.layers()
	if len(layers) > 0 {
		// Only the top dialog fades what is beneath, so the screen fades once.
		top := &layers[len(layers)-1]
		*top = top.Backdrop(fx.Recolor{Fg: m.palette.Ghost})
	}
	return bloom.Overlay(m.form(), layers...)
}

// compact is the screen below the minimum size: a message or confirmation
// without its box, so its choices stay in sight, or a request to resize.
func (m Model) compact() bloom.FlexNode {
	_, muted, text, accent := m.styles()
	var title string
	var lines []string
	switch {
	case m.problem != "":
		title, lines = "Message", m.problemLines(m.width)
	case m.mode == discard || m.mode == reloadConfirm:
		var question string
		title, question = m.confirmText()
		lines = m.wrapTo(text.Render(question), m.width)
	default:
		return bloom.Column(
			bloom.Text("Resize to at least 60×18.").Style(text),
			bloom.Text("Your draft is preserved.").Style(muted),
			bloom.Text("esc back").Style(muted),
		)
	}
	buttons := make([]bloom.Child, 0, 2)
	for _, b := range m.dialogButtons() {
		buttons = append(buttons, m.button(b))
	}
	start := min(m.offset, max(0, len(lines)-1))
	// The buttons come before the text, so the text gives way first.
	return bloom.Column(
		bloom.Text(title).Style(accent).Truncate(),
		bloom.Wrap(buttons...),
		bloom.Fill(bloom.Scroll(bloom.Text(strings.Join(lines, "\n")).NoWrap(), start)),
	)
}

// form is the settings list with its header and footer.
func (m Model) form() bloom.BoxNode {
	heading, muted, _, _ := m.styles()
	path := m.result.Path
	if path == "" && m.migration != nil {
		path = m.migration.LegacyPath
	}
	rule := bloom.Text(strings.Repeat("─", max(1, m.width-4))).Style(muted).NoWrap()
	header := make([]bloom.Child, 0, 5)
	header = append(header,
		bloom.Text("REX SESH / SETTINGS").Style(heading).Truncate(),
		bloom.Text(strings.ReplaceAll(safe(path), "\n", "\\n")).Style(muted).Truncate(),
		bloom.Text(fmt.Sprintf("%d pending changes", len(m.changes()))).Style(muted).Truncate(),
		rule,
	)
	if m.migration != nil {
		return bloom.Box(lipgloss.NewStyle().Padding(0, 2), bloom.Column(header...))
	}
	rows, selected := m.rows()
	list := bloom.List(len(rows), func(i int) bloom.Child { return rows[i] }).
		Keep(selected).ID(listID).
		On(on.Scroll(func(_, dy int) tea.Cmd {
			if dy == 0 {
				return nil
			}
			return func() tea.Msg { return wheelMsg{delta: dy} }
		}))
	f := m.fields[m.cursor]
	help := m.wrapTo(safe(f.key+" — "+f.help), m.width-4)
	foot := []bloom.Child{rule, bloom.Text(strings.Join(help[:min(2, len(help))], "\n")).Style(muted)}
	if m.status != "" {
		foot = append(foot, bloom.Text(safe(m.status)).Style(lipgloss.NewStyle().Foreground(m.palette.Green)).Truncate())
	}
	foot = append(foot, bloom.Row(
		bloom.Fill(bloom.Text("↑/↓ select · enter edit").Style(muted).Truncate()),
		m.button(button{formButtons, "Revert", keyRevert}),
		m.button(button{formButtons, "Review", keySave}),
		m.button(button{formButtons, "Close", keyEsc}),
	))
	children := append(header, bloom.Fill(bloom.Row(bloom.Fill(list), bloom.Fixed(1, bloom.ScrollbarOf(listID)))))
	children = append(children, foot...)
	return bloom.Box(lipgloss.NewStyle().Padding(0, 2), bloom.Column(children...))
}

// rows are the form's lines, section titles between the fields, and the
// line of the selected field.
func (m Model) rows() ([]bloom.Child, int) {
	section := lipgloss.NewStyle().Foreground(m.palette.Violet).Bold(true)
	var rows []bloom.Child
	selected, previous := 0, ""
	for i, f := range m.fields {
		if g := group(f.key); g != previous {
			rows = append(rows, bloom.Text(section.Render(g)).NoWrap())
			previous = g
		}
		mark := " "
		if f.changed() {
			mark = "*"
		}
		label := fmt.Sprintf("%s %-25s %s", mark, f.label, safe(control(f.value, f.choices)))
		style := lipgloss.NewStyle().Foreground(m.palette.Text)
		prefix := "  "
		switch {
		case i == m.cursor:
			style = lipgloss.NewStyle().Foreground(m.palette.Accent).Bold(true)
			prefix = "› "
			selected = len(rows)
		case f.changed():
			style = lipgloss.NewStyle().Foreground(m.palette.Warning)
		}
		rows = append(rows, bloom.Text(prefix+label).Style(style).Truncate().
			HoverStyle(style.Foreground(m.palette.Accent)).
			ID(rowIDs.Sub(f.key)).On(on.Click(send(rowMsg{index: i}))))
	}
	return rows, selected
}

// control draws a value as the control that edits it.
func control(v any, choices []string) string {
	if b, ok := v.(bool); ok {
		if b {
			return "[x] on"
		}
		return "[ ] off"
	}
	if len(choices) > 0 {
		return "‹ " + fmt.Sprint(v) + " ›"
	}
	return display(v)
}

func (m Model) migrationLines() []string {
	body := "Convert legacy config?\n\nSource: " + safe(m.migration.LegacyPath) + "\nDestination: " + safe(m.migration.NativePath) + "\n\nImports will be flattened. Formatting and defaults may be normalized. The source and imported files remain unchanged. An existing destination will not be overwritten."
	return m.wrapTo(body, m.dialogInner())
}

// confirmText is the title and question of a discard or reload confirmation.
func (m Model) confirmText() (title, question string) {
	if m.mode == reloadConfirm {
		return "Reload settings", "Reload the file and discard this draft?"
	}
	return "Discard changes", "Discard unsaved edits and return?"
}

func (m Model) problemLines(width int) []string {
	lines := m.wrapTo(safe(m.problem), width)
	for i := range lines {
		lines[i] = lipgloss.NewStyle().Foreground(m.palette.Warning).Render(lines[i])
	}
	return lines
}

// layers are the dialogs open over the form, the top one last.
func (m Model) layers() []bloom.LayerNode {
	var layers []bloom.LayerNode
	_, _, text, _ := m.styles()
	accent := m.border(false)
	switch m.mode {
	case saving:
		layers = append(layers, m.dialog(accent, "Saving…", nil, nil, nil))
	case migration:
		layers = append(layers, m.dialog(accent, "Migrate settings", []bloom.Child{m.scrolled(m.migrationLines())}, m.modeButtons(), nil))
	case review:
		lines := m.reviewLines()
		layers = append(layers, m.dialog(accent, "Review changes", []bloom.Child{m.scrolled(lines)}, m.modeButtons(), &keyNo))
	case discard, reloadConfirm:
		layers = append(layers, m.formDialogs(m.back)...)
		title, question := m.confirmText()
		layers = append(layers, m.dialog(m.border(true), title, []bloom.Child{bloom.Text(question).Style(text)}, m.modeButtons(), &keyNo))
	default:
		layers = append(layers, m.formDialogs(m.mode)...)
	}
	if m.problem != "" {
		lines := m.problemLines(m.dialogInner())
		layers = append(layers, m.dialog(m.border(true), "Message", []bloom.Child{m.scrolled(lines)}, m.messageButtons(), &keyEsc))
	}
	return layers
}

// formDialogs are the editors open in mode, an item editor over its list.
func (m Model) formDialogs(mode mode) []bloom.LayerNode {
	switch mode {
	case editing:
		return []bloom.LayerNode{m.editorDialog(mode)}
	case array:
		return []bloom.LayerNode{m.listDialog()}
	case arrayEditing:
		return []bloom.LayerNode{m.listDialog(), m.editorDialog(mode)}
	}
	return nil
}

// editorDialog is the text or number editor open in mode, which a
// confirmation over it keeps in m.back.
func (m Model) editorDialog(mode mode) bloom.LayerNode {
	f := m.fields[m.cursor]
	_, muted, _, _ := m.styles()
	help := bloom.Text(strings.Join(m.wrapTo(safe(f.help), m.dialogInner()), "\n")).Style(muted)
	var editor bloom.Child
	hint := "\\t tab · \\\\ backslash · enter newline"
	if _, numeric := f.value.(int); numeric && mode == editing {
		editor = bloom.Text(m.input.View()).Cursor(m.input.Cursor()).ID(editorID).Focusable()
		hint = "A whole number of at least 1."
	} else {
		editor = bloom.Text(m.area.View()).Cursor(m.area.Cursor()).ID(editorID).Focusable()
	}
	title := f.label
	if mode == arrayEditing {
		title += " item"
	}
	buttons := []button{{editorButtons, "Cancel", keyEsc}, {editorButtons, "Apply", keySave}}
	return m.dialog(m.border(false), title, []bloom.Child{help, editor, bloom.Text(hint).Style(muted)}, buttons, nil)
}

func (m Model) listDialog() bloom.LayerNode {
	f := m.fields[m.cursor]
	_, muted, text, accent := m.styles()
	var body bloom.Child = bloom.Text("Empty list. Press a to add an item.").Style(muted)
	if len(m.list) > 0 {
		items := bloom.List(len(m.list), func(i int) bloom.Child {
			style, mark := text, "  "
			if i == m.listCursor {
				style, mark = accent, "› "
			}
			return bloom.Text(mark + safe(display(m.list[i]))).Style(style).Truncate().
				HoverStyle(style.Foreground(m.palette.Accent)).
				ID(itemIDs.Sub(i)).On(on.Click(send(itemMsg{index: i})))
		}).Keep(m.listCursor)
		body = bloom.Fixed(min(len(m.list), m.bodyRows()), items)
	}
	buttons := []button{{listButtons, "Add", keyOf('a', 0)}, {listButtons, "Edit", keyOf('e', 0)}, {listButtons, "Delete", keyOf('d', 0)}, {listButtons, "Cancel", keyEsc}, {listButtons, "Apply", keySave}}
	return m.dialog(m.border(false), f.label, []bloom.Child{body, bloom.Text("ctrl+↑/↓ move the selected item").Style(muted)}, buttons, nil)
}

func (m Model) reviewLines() []string {
	label := lipgloss.NewStyle().Foreground(m.palette.Accent).Bold(true)
	muted := lipgloss.NewStyle().Foreground(m.palette.Muted)
	before := lipgloss.NewStyle().Foreground(m.palette.Warning)
	after := lipgloss.NewStyle().Foreground(m.palette.Green)
	width := m.dialogInner()
	var lines []string
	if m.doc.Missing {
		lines = append(lines, m.wrapTo("Create "+safe(m.doc.SelectedPath), width)...)
		lines = append(lines, "")
	}
	for _, field := range m.fields {
		if field.changed() {
			lines = append(lines, m.wrapTo(label.Render(field.label)+" "+muted.Render("("+field.key+")")+"\n  "+before.Render(safe(display(field.original)))+muted.Render(" → ")+after.Render(safe(display(field.value))), width)...)
		}
	}
	lines = append(lines, "", "Only edited settings will be written.")
	for key := range m.changes() {
		if key == "list.source_order" || key == "list.blacklist" {
			lines = append(lines, m.wrapTo("Edited arrays are reformatted; their comments are retained but may move above the elements.", width)...)
			break
		}
	}
	return lines
}

// View draws the form, and any dialog over it, on the editor's bloom root.
func (m Model) View() tea.View {
	view := m.ui.View(m.width, m.height, m.layout())
	view.AltScreen = true
	return view
}
