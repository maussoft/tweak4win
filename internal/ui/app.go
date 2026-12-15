//go:build windows

// Package ui is the window of tweak4win: tabs with a list of settings
// each, as in O&O ShutUp10++. Every row shows whether its setting is
// applied, read from Windows; a click on its box applies it or puts back
// the default of Windows, at once.
package ui

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/maussoft/tweak4win/internal/tweak"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
	"golang.org/x/sys/windows"
)

const appName = "tweak4win"

// repoURL is the page of tweak4win on GitHub.
const repoURL = "https://github.com/maussoft/tweak4win"

// wmLater runs the functions of App.later, after the current message.
const wmLater = co.WM(0x8000 + 1) // WM_APP + 1

// row is one setting in a list.
type row struct {
	t       *tweak.Tweak
	state   tweak.State
	pending bool   // waiting to be changed, or being changed
	busy    bool   // being changed
	err     string // why the last change failed
}

// page is one tab: its label in the strip at the top, its list and its
// preset buttons.
type page struct {
	tab     *tweak.Tab
	label   *ui.Static
	list    *ui.ListView
	presets []*ui.Button
	rows    []*row

	colLevel, colStatus, colEffect int // -1 when the column is not there
}

// job is one change, or a restore point when r is nil.
type job struct {
	p  *page
	r  *row
	on bool
}

// App is the window and what it knows.
type App struct {
	version string
	demo    bool
	be      backend

	wnd      *ui.Main
	pages    []*page
	bar      *ui.Static // the line under the current tab
	subtitle *ui.Static
	link     *ui.Static
	detail   *ui.Edit
	status   *ui.Static
	undo     *ui.Button
	restore  *ui.Button

	tabFont, tabBold uintptr

	cur      int
	quiet    int  // > 0 while the boxes are set by the program
	read     bool // the states are read
	queue    []job
	working  bool
	asked    bool         // the question about a restore point was asked
	effect   tweak.Effect // the latest moment one of the changes takes effect
	failed   int          // changes that failed since the queue was last empty
	note     string       // what the status line says besides the count
	closing  bool         // close the window when the work stops
	deferred []func()
}

// Run shows the window until it is closed.
func Run(version string, demoMode bool) int {
	initTheme()
	a := &App{version: version, demo: demoMode}
	if demoMode {
		a.be = newDemo()
	} else {
		a.be = real{}
	}
	title := appName + " " + version + " (alpha)"
	if demoMode {
		title += " - demo, nothing is changed"
	}
	o := ui.OptsMain().
		Title(title).
		ClassName(appName).
		Size(ui.Dpi(900, 652)).
		Style(co.WS_CAPTION | co.WS_SYSMENU | co.WS_CLIPCHILDREN | co.WS_BORDER |
			co.WS_MINIMIZEBOX | co.WS_MAXIMIZEBOX | co.WS_SIZEBOX).
		ClassBrush(win.HBRUSH(solidBrush(colors.dialog)))
	if hasIcon() {
		o.ClassIconId(1)
	}
	a.wnd = ui.NewMain(o)
	a.build()
	a.events()
	return a.wnd.RunAsMain()
}

// Where the tabs are in the strip, in units of 96 dpi.
var tabX = []int{24, 160, 262}
var tabW = []int{124, 90, 80}

// build makes the controls.
func (a *App) build() {
	w := a.wnd
	static := func(x, y, cx, cy int, lay ui.LAY, style co.SS) *ui.Static {
		return ui.NewStatic(w, ui.OptsStatic().Position(ui.Dpi(x, y)).Size(ui.Dpi(cx, cy)).
			Layout(lay).CtrlStyle(co.SS_LEFT|co.SS_NOPREFIX|style))
	}
	tabs := tweak.Tabs()
	for i, tab := range tabs {
		p := &page{tab: tab, colLevel: -1}
		p.label = ui.NewStatic(w, ui.OptsStatic().Text(tab.Name).Position(ui.Dpi(tabX[i], 14)).
			Size(ui.Dpi(tabW[i], 32)).CtrlStyle(co.SS_LEFT|co.SS_NOPREFIX|co.SS_NOTIFY))
		o := ui.OptsListView().Position(ui.Dpi(24, 104)).Size(ui.Dpi(852, 360)).
			Layout(ui.LAY_RESIZE_RESIZE).
			CtrlStyle(co.LVS_REPORT | co.LVS_NOSORTHEADER | co.LVS_SHOWSELALWAYS | co.LVS_SINGLESEL).
			CtrlExStyle(co.LVS_EX_CHECKBOXES | co.LVS_EX_FULLROWSELECT | co.LVS_EX_DOUBLEBUFFER | co.LVS_EX_LABELTIP)
		col := 1
		if tab.Levels {
			o.Column("Setting", ui.DpiX(450)).Column("Recommended", ui.DpiX(100))
			p.colLevel, col = 1, 2
		} else {
			o.Column("Setting", ui.DpiX(550))
		}
		o.Column("Status", ui.DpiX(120)).Column("Takes effect", ui.DpiX(110))
		p.colStatus, p.colEffect = col, col+1
		p.list = ui.NewListView(w, o)
		x := 24
		for _, pr := range tab.Presets {
			width := max(100, 7*len(pr.Name)+20)
			p.presets = append(p.presets, ui.NewButton(w, ui.OptsButton().Text(pr.Name).
				Position(ui.Dpi(x, 612)).Width(ui.DpiX(width)).Layout(ui.LAY_HOLD_MOVE)))
			x += width + 8
		}
		for _, t := range tab.Tweaks {
			p.rows = append(p.rows, &row{t: t})
		}
		a.pages = append(a.pages, p)
	}
	a.bar = static(tabX[0], 46, tabW[0], 3, ui.LAY_HOLD_HOLD, 0)
	a.subtitle = static(24, 58, 852, 40, ui.LAY_RESIZE_HOLD, 0)
	a.link = ui.NewStatic(w, ui.OptsStatic().Text(strings.TrimPrefix(repoURL, "https://")).
		Position(ui.Dpi(656, 24)).Size(ui.Dpi(220, 20)).Layout(ui.LAY_MOVE_HOLD).
		CtrlStyle(co.SS_RIGHT|co.SS_NOPREFIX|co.SS_NOTIFY))
	a.detail = ui.NewEdit(w, ui.OptsEdit().Position(ui.Dpi(24, 472)).Width(ui.DpiX(852)).Height(ui.DpiY(100)).
		Layout(ui.LAY_RESIZE_MOVE).
		CtrlStyle(co.ES_MULTILINE|co.ES_READONLY|co.ES_AUTOVSCROLL|co.ES_NOHIDESEL).
		WndStyle(co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP|co.WS_VSCROLL))
	a.status = static(24, 582, 852, 20, ui.LAY_RESIZE_MOVE, co.SS_ENDELLIPSIS)
	a.undo = ui.NewButton(w, ui.OptsButton().Text("&Undo all").Position(ui.Dpi(668, 612)).
		Width(ui.DpiX(100)).Layout(ui.LAY_MOVE_MOVE))
	a.restore = ui.NewButton(w, ui.OptsButton().Text("Restore &point").Position(ui.Dpi(776, 612)).
		Width(ui.DpiX(100)).Layout(ui.LAY_MOVE_MOVE))
}

func (a *App) events() {
	on := a.wnd.On()
	on.WmCreate(func(_ ui.WmCreate) int {
		lf := messageFont()
		lf.Height = lf.Height * 3 / 2
		a.tabFont = createFont(&lf)
		lf.Weight = 600
		a.tabBold = createFont(&lf)
		for _, p := range a.pages {
			a.fill(p)
		}
		themeWindow(a.wnd.Hwnd())
		a.show(0)
		a.readAll()
		return 0
	})
	on.WmDestroy(func() {
		deleteObject(a.tabFont)
		deleteObject(a.tabBold)
	})
	on.Wm(wmLater, func(_ ui.Wm) uintptr {
		fns := a.deferred
		a.deferred = nil
		for _, fn := range fns {
			fn()
		}
		return 0
	})
	on.WmCtlColorStatic(func(p ui.WmCtlColor) win.HBRUSH {
		back, text := colors.dialog, colors.text
		switch h := p.HwndControl(); h {
		case a.bar.Hwnd():
			back = colors.accent
		case a.detail.Hwnd():
			back = colors.field
		case a.subtitle.Hwnd(), a.status.Hwnd():
			text = colors.dim
		case a.link.Hwnd():
			text = colors.accent
		default:
			for i, pg := range a.pages {
				if h == pg.label.Hwnd() && i != a.cur {
					text = colors.dim
				}
			}
		}
		procSetTextColor.Call(uintptr(p.Hdc()), uintptr(text))
		procSetBkColor.Call(uintptr(p.Hdc()), uintptr(back))
		return win.HBRUSH(solidBrush(back))
	})
	on.Wm(co.WM(wmSettingChange), func(p ui.Wm) uintptr {
		if p.LParam != 0 && windows.UTF16PtrToString(*(**uint16)(unsafe.Pointer(&p.LParam))) == "ImmersiveColorSet" && loadTheme() {
			procSetClassLongPtrW.Call(uintptr(a.wnd.Hwnd()), ^uintptr(9), solidBrush(colors.dialog)) // GCLP_HBRBACKGROUND (-10)
			themeWindow(a.wnd.Hwnd())
		}
		return 0
	})
	on.WmClose(func() {
		if a.working {
			if !ui.MsgOkCancel(a.wnd, appName, "Stop?",
				"tweak4win stops after the change it is making now. What is changed stays changed.", "Stop") {
				return
			}
			for _, j := range a.queue {
				if j.r != nil {
					j.r.pending = false
				}
			}
			a.queue = nil
			a.closing = true
			return
		}
		a.wnd.Hwnd().DestroyWindow()
	})
	a.link.On().StnClicked(func() { openURL(a.wnd.Hwnd(), repoURL) })
	on.WmSetCursor(func(p ui.WmSetCursor) bool {
		if p.Hwnd() == a.link.Hwnd() {
			procSetCursor.Call(loadCursor(idcHand))
			return true
		}
		for _, pg := range a.pages {
			if p.Hwnd() == pg.label.Hwnd() {
				procSetCursor.Call(loadCursor(idcHand))
				return true
			}
		}
		return a.wnd.Hwnd().DefWindowProc(co.WM_SETCURSOR, p.Raw.WParam, p.Raw.LParam) != 0
	})
	for i, pg := range a.pages {
		pg.label.On().StnClicked(func() { a.show(i) })
		pg.list.On().LvnItemChanged(func(p *win.NMLISTVIEW) { a.onItemChanged(pg, p) })
		pg.list.On().NmCustomDraw(func(p *win.NMLVCUSTOMDRAW) co.CDRF { return a.customDraw(pg, p) })
		for j, b := range pg.presets {
			b.On().BnClicked(func() { a.applyPreset(pg, pg.tab.Presets[j]) })
		}
	}
	a.undo.On().BnClicked(a.undoAll)
	a.restore.On().BnClicked(func() {
		a.asked = true
		a.enqueue([]job{{}})
	})
}

// later runs fn after the current message: for what must not happen
// inside a notification of a list, such as changing its boxes.
func (a *App) later(fn func()) {
	a.deferred = append(a.deferred, fn)
	a.wnd.Hwnd().PostMessage(wmLater, 0, 0)
}

// fill puts the rows of a page in its list, in groups by category.
func (a *App) fill(p *page) {
	l := p.list
	a.quiet++
	defer func() { a.quiet-- }()
	l.SetRedraw(false)
	defer l.SetRedraw(true)
	// Wine has no groups in its lists: there the category goes in front
	// of the title.
	ret, _ := l.Hwnd().SendMessage(co.LVM_ENABLEGROUPVIEW, 1, 0)
	grouped := ret == 1
	groups := map[string]int{}
	for i, cat := range p.tab.Categories() {
		groups[cat] = i + 1
		if grouped {
			insertGroup(l, i+1, cat)
		}
	}
	for i, r := range p.rows {
		texts := []string{r.t.Title}
		if !grouped {
			texts[0] = r.t.Category + ": " + r.t.Title
		}
		if p.colLevel >= 0 {
			texts = append(texts, r.t.Level.String())
		}
		texts = append(texts, "Reading...", r.t.Effect.String())
		l.AddItem(texts...)
		if !grouped {
			continue
		}
		lvi := win.LVITEM{Mask: co.LVIF_GROUPID, IItem: int32(i), IGroupId: co.LVI_GROUPID(groups[r.t.Category])}
		l.Hwnd().SendMessage(co.LVM_SETITEM, 0, win.LPARAM(unsafe.Pointer(&lvi)))
	}
}

// readAll reads the state of every setting, which takes a moment for the
// services.
func (a *App) readAll() {
	a.note = "Reading the settings of Windows..."
	a.updateStatus()
	go func() {
		states := make([][]tweak.State, len(a.pages))
		for i, p := range a.pages {
			for _, r := range p.rows {
				states[i] = append(states[i], a.be.Read(r.t))
			}
		}
		a.wnd.UiThread(func() {
			for i, p := range a.pages {
				for j, r := range p.rows {
					r.state = states[i][j]
					a.updateRow(p, j)
				}
			}
			a.read = true
			a.note = ""
			a.updateStatus()
			a.showDetail()
		})
	}()
}

// show goes to a tab.
func (a *App) show(i int) {
	a.cur = i
	for j, p := range a.pages {
		cmd := co.SW_HIDE
		if j == i {
			cmd = co.SW_SHOW
		}
		p.list.Hwnd().ShowWindow(cmd)
		for _, b := range p.presets {
			b.Hwnd().ShowWindow(cmd)
		}
		font := a.tabFont
		if j == i {
			font = a.tabBold
		}
		p.label.Hwnd().SendMessage(co.WM_SETFONT, win.WPARAM(font), 1)
	}
	a.bar.Hwnd().SetWindowPos(0, win.POINT{X: int32(ui.DpiX(tabX[i])), Y: int32(ui.DpiY(46))},
		win.SIZE{Cx: int32(ui.DpiX(tabW[i] - 8)), Cy: int32(ui.DpiY(3))}, co.SWP_NOZORDER|co.SWP_NOACTIVATE)
	a.subtitle.Hwnd().SetWindowText(a.pages[i].tab.Subtitle)
	a.updateStatus()
	a.showDetail()
}

// rowText is what the Status column says.
func rowText(r *row) string {
	switch {
	case r.busy:
		return "Changing..."
	case r.pending:
		return "Waiting..."
	case r.err != "":
		return "Failed"
	case r.state == tweak.Unknown:
		return "Reading..."
	}
	return r.state.String()
}

// updateRow shows the state of a row: the box and the Status column.
func (a *App) updateRow(p *page, i int) {
	r := p.rows[i]
	a.quiet++
	setChecked(p.list, i, r.state == tweak.On)
	a.quiet--
	p.list.Item(i).SetText(p.colStatus, rowText(r))
}

// onItemChanged handles a click on a box and a change of the selection.
func (a *App) onItemChanged(p *page, n *win.NMLISTVIEW) {
	if a.quiet > 0 || n.UChanged&co.LVIF_STATE == 0 || n.IItem < 0 {
		return
	}
	i := int(n.IItem)
	if (n.UNewState^n.UOldState)&co.LVIS_STATEIMAGEMASK == 0 {
		if (n.UNewState^n.UOldState)&co.LVIS_SELECTED != 0 {
			a.showDetail()
		}
		return
	}
	if (n.UOldState>>12)&0xf == 0 {
		return // the box appears
	}
	on := (n.UNewState>>12)&0xf == 2
	a.later(func() { a.toggle(p, i, on) })
}

// toggle applies or undoes the setting of a row, after a click on its box.
func (a *App) toggle(p *page, i int, on bool) {
	r := p.rows[i]
	switch {
	case !a.read || r.pending:
	case r.state == tweak.Unavailable:
		a.note = "This setting is not available on this computer."
	default:
		if a.askRestorePoint() {
			a.enqueue([]job{{p: p, r: r, on: on}})
			return
		}
	}
	a.updateRow(p, i) // put the box back
	a.updateStatus()
}

// askRestorePoint asks, before the first change, whether to make a restore
// point. It reports false when the change should not be made.
func (a *App) askRestorePoint() bool {
	if a.asked {
		return true
	}
	ret, _ := a.wnd.Hwnd().MessageBox(
		"Make a restore point of Windows before the first change?\n\n"+
			"With a restore point, System Restore can put back the settings of Windows as they are now, "+
			"also when tweak4win is gone. Making one takes a minute.\n\n"+
			"Yes makes one, No goes on without, Cancel changes nothing.",
		appName, co.MB_YESNOCANCEL|co.MB_ICONQUESTION)
	switch ret {
	case co.ID_CANCEL:
		return false
	case co.ID_YES:
		a.asked = true
		a.queue = append(a.queue, job{})
	default:
		a.asked = true
	}
	return true
}

// enqueue adds changes to the queue and starts the work.
func (a *App) enqueue(jobs []job) {
	for _, j := range jobs {
		if j.r != nil {
			j.r.pending = true
			j.r.err = ""
			a.updateRow(j.p, indexOf(j.p, j.r))
		}
	}
	a.queue = append(a.queue, jobs...)
	a.next()
}

func indexOf(p *page, r *row) int {
	for i, x := range p.rows {
		if x == r {
			return i
		}
	}
	return -1
}

// next starts the first change in the queue, on its own goroutine. One
// change is made at a time.
func (a *App) next() {
	if a.working {
		return
	}
	if len(a.queue) == 0 {
		if a.closing {
			a.wnd.Hwnd().DestroyWindow()
			return
		}
		if a.failed > 0 {
			n := a.failed
			a.failed = 0
			ui.MsgWarn(a.wnd, appName, "Not everything was changed",
				fmt.Sprintf("%s failed. Select a row marked Failed to see why.", plural(n, "change", "changes")))
		}
		a.updateStatus()
		return
	}
	j := a.queue[0]
	a.queue = a.queue[1:]
	a.working = true
	if j.r == nil {
		a.note = "Making a restore point..."
		a.updateStatus()
		a.restore.Hwnd().EnableWindow(false)
		go func() {
			err := a.be.RestorePoint(context.Background())
			a.wnd.UiThread(func() {
				a.working = false
				a.restore.Hwnd().EnableWindow(true)
				a.note = "A restore point was made."
				if err != nil {
					a.note = "No restore point was made."
					slog.Error("restore point", "err", err)
					ui.MsgError(a.wnd, appName, "No restore point was made",
						err.Error()+"\n\nIs System Protection on for the drive of Windows? "+
							"See Control Panel, System, System protection.")
				}
				a.next()
			})
		}()
		return
	}
	j.r.busy = true
	a.updateRow(j.p, indexOf(j.p, j.r))
	a.updateStatus()
	go func() {
		err := a.be.Set(j.r.t, j.on)
		st := a.be.Read(j.r.t)
		a.wnd.UiThread(func() {
			a.working = false
			r := j.r
			r.busy, r.pending, r.state = false, false, st
			if err != nil {
				r.err = err.Error()
				a.failed++
			} else if r.t.Effect > a.effect {
				a.effect = r.t.Effect
			}
			a.note = ""
			a.updateRow(j.p, indexOf(j.p, r))
			a.showDetail()
			a.next()
		})
	}()
}

// applyPreset applies the tweaks of a preset and undoes the ones it turns
// off, after a question.
func (a *App) applyPreset(p *page, pr tweak.Preset) {
	if !a.read {
		return
	}
	var jobs []job
	for _, r := range p.rows {
		want, ok := pr.Set[r.t.ID]
		if !ok || r.pending || r.state == tweak.Unavailable {
			continue
		}
		if (want && r.state != tweak.On) || (!want && r.state != tweak.Off) {
			jobs = append(jobs, job{p: p, r: r, on: want})
		}
	}
	name := strings.ReplaceAll(pr.Name, "&", "")
	if len(jobs) == 0 {
		ui.MsgOk(a.wnd, appName, "Nothing to change", "The settings of \""+name+"\" are applied already.")
		return
	}
	var list []string
	for _, j := range jobs {
		verb := "Apply: "
		if !j.on {
			verb = "Undo: "
		}
		list = append(list, verb+j.r.t.Title)
	}
	if len(list) > 15 {
		list = append(list[:14], fmt.Sprintf("and %d more", len(list)-14))
	}
	if !ui.MsgOkCancel(a.wnd, appName, name+"?",
		fmt.Sprintf("%s:\n\n%s", plural(len(jobs), "setting changes", "settings change"), strings.Join(list, "\n")), "Change") {
		return
	}
	if a.askRestorePoint() {
		a.enqueue(jobs)
	}
}

// undoAll puts back the default of Windows for every setting of the
// current tab that is not at the default.
func (a *App) undoAll() {
	if !a.read {
		return
	}
	p := a.pages[a.cur]
	var jobs []job
	for _, r := range p.rows {
		switch r.state {
		case tweak.On, tweak.Partly, tweak.Other:
			if !r.pending {
				jobs = append(jobs, job{p: p, r: r, on: false})
			}
		}
	}
	if len(jobs) == 0 {
		ui.MsgOk(a.wnd, appName, "Nothing to undo", "Every setting on the "+p.tab.Name+" tab is at the default of Windows.")
		return
	}
	if !ui.MsgOkCancel(a.wnd, appName, "Undo all?",
		fmt.Sprintf("%s on the %s tab go back to the default of Windows.", plural(len(jobs), "setting", "settings"), p.tab.Name),
		"Undo") {
		return
	}
	if a.askRestorePoint() {
		a.enqueue(jobs)
	}
}

// updateStatus shows how many settings of the tab are applied, and what
// still needs a restart.
func (a *App) updateStatus() {
	p := a.pages[a.cur]
	text := a.note
	if a.read && text == "" {
		applied, avail := 0, 0
		for _, r := range p.rows {
			if r.state != tweak.Unavailable {
				avail++
			}
			if r.state == tweak.On {
				applied++
			}
		}
		text = fmt.Sprintf("%d of %d settings on this tab are applied.", applied, avail)
		if n := len(a.queue); a.working || n > 0 {
			text = fmt.Sprintf("Changing, %d to go...", n+1)
		}
	}
	switch a.effect {
	case tweak.Restart:
		text += " Restart Windows to finish the changes."
	case tweak.SignOut:
		text += " Sign out and in again to finish the changes."
	}
	a.status.Hwnd().SetWindowText(text)
}

// showDetail shows what the selected setting does.
func (a *App) showDetail() {
	p := a.pages[a.cur]
	sel := p.list.SelectedItems()
	if len(sel) == 0 {
		a.detail.SetText("Select a setting to see what it does and what it changes. " +
			"Tick its box to apply it; untick it to put back the default of Windows.")
		return
	}
	r := p.rows[sel[0].Index()]
	t := r.t
	var b strings.Builder
	fmt.Fprintf(&b, "%s\r\n%s\r\n\r\n", t.Title, t.About)
	who := "only the user that runs tweak4win"
	if t.AllUsers() {
		who = "every user of this computer"
	}
	fmt.Fprintf(&b, "Status: %s. Takes effect: %s. For %s.", rowText(r), strings.ToLower(t.Effect.String()), who)
	if p.colLevel >= 0 {
		fmt.Fprintf(&b, " Recommended: %s.", strings.ToLower(t.Level.String()))
	}
	if r.err != "" {
		fmt.Fprintf(&b, "\r\nThe last change failed: %s", r.err)
	}
	b.WriteString("\r\n")
	for _, c := range t.Changes() {
		fmt.Fprintf(&b, "\r\n%s", c)
	}
	a.detail.SetText(b.String())
}

// customDraw colours the Recommended and Status columns: green, yellow
// and red, as in O&O ShutUp10++.
func (a *App) customDraw(p *page, cd *win.NMLVCUSTOMDRAW) co.CDRF {
	switch cd.Nmcd.DwDrawStage {
	case co.CDDS_PREPAINT:
		return co.CDRF_NOTIFYITEMDRAW
	case co.CDDS_ITEMPREPAINT:
		if cd.DwItemType != co.LVCDI_ITEM {
			return co.CDRF_DODEFAULT
		}
		return co.CDRF_NOTIFYSUBITEMDRAW
	case co.CDDS_ITEMPREPAINT | co.CDDS_SUBITEM:
		i := int(cd.Nmcd.DwItemSpec)
		if i < 0 || i >= len(p.rows) {
			return co.CDRF_DODEFAULT
		}
		r := p.rows[i]
		c := colors.text
		switch {
		case r.state == tweak.Unavailable:
			c = colors.dim
		case int(cd.ISubItem) == p.colLevel:
			switch r.t.Level {
			case tweak.Recommended:
				c = colors.good
			case tweak.Limited:
				c = colors.limited
			case tweak.NotRecommended:
				c = colors.bad
			}
		case int(cd.ISubItem) == p.colStatus:
			switch {
			case r.pending:
				c = colors.accent
			case r.err != "":
				c = colors.bad
			case r.state == tweak.On:
				c = colors.good
			case r.state == tweak.Partly, r.state == tweak.Other:
				c = colors.limited
			case r.state == tweak.Off:
				c = colors.dim
			}
		case int(cd.ISubItem) == p.colEffect:
			c = colors.dim
		}
		cd.ClrText = win.COLORREF(c)
		return co.CDRF_NEWFONT
	}
	return co.CDRF_DODEFAULT
}

func plural(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, more)
}

// lvGroup is LVGROUP.
type lvGroup struct {
	cbSize, mask                uint32
	pszHeader                   *uint16
	cchHeader                   int32
	pszFooter                   *uint16
	cchFooter                   int32
	iGroupID                    int32
	stateMask, state, uAlign    uint32
	pszSubtitle                 *uint16
	cchSubtitle                 uint32
	pszTask                     *uint16
	cchTask                     uint32
	pszDescriptionTop           *uint16
	cchDescriptionTop           uint32
	pszDescriptionBottom        *uint16
	cchDescriptionBottom        uint32
	iTitleImage, iExtendedImage int32
	iFirstItem                  int32
	cItems                      uint32
	pszSubsetTitle              *uint16
	cchSubsetTitle              uint32
}

// insertGroup adds a group with a header to a list.
func insertGroup(l *ui.ListView, id int, header string) {
	g := lvGroup{
		mask:      0x1 | 0x4 | 0x10, // LVGF_HEADER | LVGF_STATE | LVGF_GROUPID
		pszHeader: utf16Ptr(header),
		iGroupID:  int32(id),
		stateMask: 0x8, // LVGS_COLLAPSIBLE
		state:     0x8,
	}
	g.cbSize = uint32(unsafe.Sizeof(g))
	l.Hwnd().SendMessage(co.LVM_INSERTGROUP, win.WPARAM(^uintptr(0)), win.LPARAM(unsafe.Pointer(&g)))
}

// setChecked checks or unchecks the box of a row.
func setChecked(l *ui.ListView, i int, on bool) {
	state := co.LVIS(1 << 12)
	if on {
		state = co.LVIS(2 << 12)
	}
	lvi := win.LVITEM{State: state, StateMask: co.LVIS_STATEIMAGEMASK}
	l.Hwnd().SendMessage(co.LVM_SETITEMSTATE, win.WPARAM(i), win.LPARAM(unsafe.Pointer(&lvi)))
}

// openURL opens a web page in the browser of the user. tweak4win runs as
// administrator and the browser should not: Explorer, which does not,
// opens it.
func openURL(owner win.HWND, url string) {
	if !onWine {
		if root, err := windows.GetSystemWindowsDirectory(); err == nil {
			if exec.Command(filepath.Join(root, "explorer.exe"), url).Start() == nil {
				return
			}
		}
	}
	shellOpen(owner, url)
}
