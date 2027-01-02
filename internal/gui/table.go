package gui

import (
	"github.com/phsc84/restoresafe/internal/gui/view"

	"github.com/phsc84/safekit/widget"
	"github.com/phsc84/safekit/win32"
)

// table shows a view.Table in a list view whose columns the user can
// widen. It is not a child the parent panel owns: a card or dialog that
// clears and rebuilds its rows keeps the table, with its column widths and
// scroll position.
type table struct {
	theme *widget.Theme
	hwnd  win32.HWND
	v     view.Table
	sig   string
	// ncols is the number of columns the list has.
	ncols int
	// rowsSig is the first column of the rows the items were built for.
	rowsSig string
	// fitted is the client width the columns were fitted to: the user's
	// widths stay until the table's width changes.
	fitted int32
	// onCheck is called when the user checks or clears the check box of row
	// i, nil for a table without check boxes; filling is set while the table
	// changes them itself.
	onCheck func(i int, checked bool)
	filling bool
}

// Heights of a table, in rows.
const tableMaxRows = 5

func newTable(t *widget.Theme, parent win32.HWND, id uintptr) *table {
	h, err := win32.CreateWindow(0, win32.WC_LISTVIEW, "",
		win32.WS_CHILD|win32.WS_VISIBLE|win32.WS_TABSTOP|win32.WS_BORDER|win32.LVS_REPORT|win32.LVS_SINGLESEL|win32.LVS_NOSORTHEADER,
		0, 0, 0, 0, parent, id)
	if err != nil {
		return &table{theme: t}
	}
	win32.ListSetupPlain(h, false)
	widget.StyleListHeader(t, h, nil)
	win32.ListEnableInfoTips(h)
	tb := &table{theme: t, hwnd: h}
	tb.restyle()
	return tb
}

// checkable gives each row a check box and keeps the selected row marked
// without the focus; onCheck learns what the user checks and clears.
func (tb *table) checkable(onCheck func(i int, checked bool)) {
	if tb.hwnd == 0 {
		return
	}
	win32.ListSetupPlain(tb.hwnd, true)
	win32.SetStyle(tb.hwnd, win32.Style(tb.hwnd)|win32.LVS_SHOWSELALWAYS)
	tb.onCheck = onCheck
}

// set shows v: new columns when they changed, new items when the rows
// changed, otherwise the texts in place.
func (tb *table) set(v view.Table) {
	if tb.hwnd == 0 {
		return
	}
	tb.filling = true
	defer func() { tb.filling = false }()
	s := tb.theme.Scale
	if sig := v.Signature(); sig != tb.sig {
		win32.ListClear(tb.hwnd)
		win32.ListDeleteColumns(tb.hwnd, tb.ncols)
		for i, c := range v.Columns {
			win32.ListInsertColumn(tb.hwnd, i, c.Title, s.Px(max(c.Width, 60)), c.Right)
		}
		tb.ncols = len(v.Columns)
		win32.SetAccessibleName(tb.hwnd, v.Name)
		tb.sig, tb.rowsSig, tb.fitted = sig, "\x01", 0
	}
	tb.v = v
	// New columns are fitted at once: a card that keeps its size doesn't
	// place the table again.
	tb.fit()
	rowsSig := ""
	for _, r := range v.Rows {
		if len(r.Cells) > 0 {
			rowsSig += r.Cells[0].Text
		}
		rowsSig += "\x00"
	}
	if rowsSig != tb.rowsSig {
		win32.SendMessage(tb.hwnd, win32.WM_SETREDRAW, 0, 0)
		win32.ListClear(tb.hwnd)
		for i, r := range v.Rows {
			item := win32.ListAddItem(tb.hwnd, cellText(r, 0), uintptr(i+1))
			for col := 1; col < len(v.Columns); col++ {
				win32.ListSetText(tb.hwnd, item, col, cellText(r, col))
			}
		}
		win32.SendMessage(tb.hwnd, win32.WM_SETREDRAW, 1, 0)
		tb.rowsSig = rowsSig
	} else {
		for i, r := range v.Rows {
			for col := 1; col < len(v.Columns); col++ {
				win32.ListSetText(tb.hwnd, i, col, cellText(r, col))
			}
		}
	}
	if tb.onCheck != nil {
		for i, r := range v.Rows {
			if win32.ListChecked(tb.hwnd, i) != r.Checked {
				win32.ListSetChecked(tb.hwnd, i, r.Checked)
			}
		}
	}
	win32.Invalidate(tb.hwnd)
}

// cellText is the text of a cell; a badge's text is drawn over it.
func cellText(r view.TableRow, col int) string {
	if col >= len(r.Cells) {
		return ""
	}
	c := r.Cells[col]
	if c.Badge != nil {
		return c.Badge.Text
	}
	return c.Text
}

// heightOf returns the height in DIPs of the table showing n rows.
func (tb *table) heightOf(n int) int32 {
	if tb.hwnd == 0 {
		return 0
	}
	s := tb.theme.Scale
	px := win32.ListViewHeight(tb.hwnd, n) + 2*win32.SystemMetric(win32.SM_CXBORDER, uint32(s)) + s.Px(2)
	return (px*96 + int32(s) - 1) / int32(s)
}

// place puts the table at r and fits the fill columns to its width.
func (tb *table) place(r win32.Rect) {
	if tb.hwnd == 0 {
		return
	}
	win32.SetWindowPos(tb.hwnd, r)
	tb.fit()
}

// fit gives the fill columns the width the others leave, when the table's
// width changed since the last fit.
func (tb *table) fit() {
	width := win32.ClientRect(tb.hwnd).Width()
	if width <= 0 || width == tb.fitted {
		return
	}
	tb.fitted = width
	s := tb.theme.Scale
	fixed, fills := int32(0), int32(0)
	for i, c := range tb.v.Columns {
		if c.Fill {
			fills++
			continue
		}
		fixed += win32.ListColumnWidth(tb.hwnd, i)
	}
	if fills == 0 {
		return
	}
	w := max((width-fixed)/fills, s.Px(80))
	for i, c := range tb.v.Columns {
		if c.Fill {
			win32.ListSetColumnWidth(tb.hwnd, i, w)
		}
	}
}

// show shows or hides the table.
func (tb *table) show(shown bool) {
	if tb.hwnd != 0 {
		setShown(tb.hwnd, shown)
	}
}

// restyle applies the theme's font after creation and DPI changes.
func (tb *table) restyle() {
	if tb.hwnd == 0 {
		return
	}
	win32.SetFont(tb.hwnd, tb.theme.Fonts.Get(widget.TextBody))
	// New columns get the widths for the new scale.
	tb.sig = ""
	if tb.ncols > 0 {
		tb.set(tb.v)
	}
}

// notify handles the table's notifications: tooltips, colors and check
// boxes. It returns false for another control's.
func (tb *table) notify(hdr *win32.NMHdr) (uintptr, bool) {
	if tb.hwnd == 0 || hdr.HwndFrom != tb.hwnd {
		return 0, false
	}
	switch hdr.Code {
	case win32.LVN_GETINFOTIP:
		n := win32.ListInfoTipOf(hdr)
		if r, ok := tb.row(int(n.Item)); ok {
			n.SetText(r.Tip)
		}
	case win32.NM_CUSTOMDRAW:
		return tb.customDraw(win32.ListDrawOf(hdr)), true
	case win32.LVN_ITEMCHANGED:
		n := win32.ListChangeOf(hdr)
		if n.Changed&win32.LVIF_STATE != 0 && (n.NewState^n.OldState)&win32.LVIS_STATEIMAGEMASK != 0 {
			tb.checkChanged(int(n.Item))
		}
	}
	return 0, true
}

// checkChanged handles a change of the check box of list item i: a
// disabled row stays as it is, any other reaches onCheck.
func (tb *table) checkChanged(i int) {
	r, ok := tb.row(i)
	if !ok || tb.onCheck == nil || tb.filling {
		return
	}
	checked := win32.ListChecked(tb.hwnd, i)
	switch {
	case checked == r.Checked:
	case r.Disabled:
		win32.ListSetChecked(tb.hwnd, i, r.Checked)
	default:
		tb.onCheck(i, checked)
	}
}

// row returns the row of list item i.
func (tb *table) row(i int) (view.TableRow, bool) {
	if i < 0 || i >= len(tb.v.Rows) {
		return view.TableRow{}, false
	}
	return tb.v.Rows[i], true
}

// customDraw colors the cells by their tone and draws the badges and
// paths over their cells.
func (tb *table) customDraw(cd *win32.NMLVCustomDraw) uintptr {
	t := tb.theme
	pal := t.Palette
	r, ok := tb.row(int(cd.ItemParam) - 1)
	col := int(cd.SubItem)
	switch cd.DrawStage {
	case win32.CDDS_PREPAINT:
		return win32.CDRF_NOTIFYITEMDRAW
	case win32.CDDS_ITEMPREPAINT:
		return win32.CDRF_NOTIFYSUBITEMDRAW
	case win32.CDDS_ITEMPREPAINT | win32.CDDS_SUBITEM:
		cd.ClrText = uint32(pal.Text)
		if !ok || col >= len(r.Cells) {
			return win32.CDRF_DODEFAULT
		}
		c := r.Cells[col]
		cd.ClrText = uint32(toneColor(pal, c.Tone))
		if c.Badge != nil || c.Path {
			return win32.CDRF_NOTIFYPOSTPAINT
		}
	case win32.CDDS_ITEMPOSTPAINT | win32.CDDS_SUBITEM:
		if !ok || col >= len(r.Cells) {
			return win32.CDRF_DODEFAULT
		}
		switch c := r.Cells[col]; {
		case c.Badge != nil:
			drawBadgeCell(cd.HDC, t, tb.hwnd, int(cd.ItemSpec), col, *c.Badge)
		case c.Path:
			drawPathCell(cd.HDC, t, tb.hwnd, int(cd.ItemSpec), col, c)
		}
	}
	return win32.CDRF_DODEFAULT
}

// cell returns a card row cell that holds the table over the row's width.
func (tb *table) cell() cell {
	return cell{hwnd: tb.hwnd, place: tb.place, fill: true}
}

// tableMinRows is the fewest rows a table that the user sizes shows.
const tableMinRows = 3

// tableHeight is the height of a table whose splitter below it the user
// drags (GUI spec OV-3, ST-3, BP-1, RW-5): as many rows as the table has,
// up to tableMaxRows, until the user drags; then as dragged; never less
// than its least. Heights are in DIPs, so that a drag outlives a DPI change.
// The page cards, the plan windows and the Restore backup window keep it,
// each with its own layout.
type tableHeight struct {
	theme *widget.Theme
	// rows returns the height in DIPs of the table showing n rows, count
	// how many rows it has.
	rows  func(n int) int32
	count func() int
	// fixedLeast keeps tableMinRows rows even when the table has fewer, as
	// the page cards do; without it the least is the table's rows, at most
	// tableMinRows, as in the windows that fit their content.
	fixedLeast bool
	// dragged is the height as the user dragged it, 0 until then.
	dragged int32
}

// least returns the least height in DIPs.
func (h *tableHeight) least() int32 {
	n := tableMinRows
	if !h.fixedLeast {
		n = min(max(h.count(), 1), tableMinRows)
	}
	return h.rows(n)
}

// want returns the height in DIPs: as dragged, or else as many rows as the
// table has, up to tableMaxRows; at least least.
func (h *tableHeight) want() int32 {
	want := h.rows(min(max(h.count(), 1), tableMaxRows))
	if h.dragged > 0 {
		want = h.dragged
	}
	return max(want, h.least())
}

// drag sets the height the user drags the table to, px pixels.
func (h *tableHeight) drag(px int32) { h.dragged = max(h.theme.Scale.Dip(px), 1) }

// reached sets the dragged height to the px pixels the table got, so that
// the next drag goes on from what shows.
func (h *tableHeight) reached(px int32) { h.dragged = h.theme.Scale.Dip(px) }

// heightOfTable returns the tableHeight of tb.
func heightOfTable(tb *table, fixedLeast bool) tableHeight {
	return tableHeight{theme: tb.theme, rows: tb.heightOf, count: func() int { return len(tb.v.Rows) }, fixedLeast: fixedLeast}
}

// tableSizer lets the user set the height of the table in a card with a
// splitter in the gap below the card; the cards below keep their height
// and move, and the page scrolls when they no longer fit.
type tableSizer struct {
	theme    *widget.Theme
	page     *widget.Panel
	card     *card
	table    *table
	splitter *widget.Splitter
	// height is the table's height; a card keeps tableMinRows rows.
	height tableHeight
}

// newTableSizer creates the splitter on page; layout lays the page out
// after a drag.
func newTableSizer(t *widget.Theme, page *widget.Panel, c *card, tb *table, layout func()) (*tableSizer, error) {
	sp, err := widget.NewSplitter(t, page.HWND(), t.Palette.Surface)
	if err != nil {
		return nil, err
	}
	page.Adopt(sp.HWND())
	z := &tableSizer{theme: t, page: page, card: c, table: tb, splitter: sp, height: heightOfTable(tb, true)}
	sp.OnMove = func(top int32) {
		z.moved(top)
		layout()
	}
	return z, nil
}

// rowHeight returns the table's height in DIPs: as the user dragged it, or
// else as many rows as it has, from tableMinRows to tableMaxRows.
func (z *tableSizer) rowHeight() int32 { return z.height.want() }

// place puts the splitter in the middle of gap, the space below the card.
func (z *tableSizer) place(gap win32.Rect) {
	split := z.theme.Scale.Px(widget.SplitterHeight)
	gap.Top += (gap.Height() - split) / 2
	gap.Bottom = gap.Top + split
	win32.SetWindowPos(z.splitter.HWND(), gap)
}

// moved sets the table's height for the splitter's new top.
func (z *tableSizer) moved(top int32) {
	s := z.theme.Scale
	tr := win32.WindowRect(z.table.hwnd)
	cr := win32.WindowRect(z.card.panel.HWND())
	tableTop := win32.ScreenToClient(z.page.HWND(), win32.Point{X: tr.Left, Y: tr.Top}).Y
	cardBottom := top - (s.Px(widget.CardGap)-s.Px(widget.SplitterHeight))/2
	z.height.drag(cardBottom - (cr.Bottom - tr.Bottom) - tableTop)
	// The table is the card's second row, below the heading.
	if len(z.card.items) > 1 {
		z.card.items[1].height = s.Px(z.rowHeight())
	}
}

// dialogTable is the table of a dialog that sizes itself to its content,
// with a splitter in the gap below it that sets its height, as in the
// Restore backup window: the dialog grows and shrinks with the table. The table
// and the splitter outlive the dialog's rebuilds, so a drag goes on over
// one.
type dialogTable struct {
	*table
	theme *widget.Theme
	split *widget.Splitter
	// arrange places the controls of the dialog.
	arrange func()
	// height is the table's height; top is its top in pixels.
	height tableHeight
	top    int32
	// st is the stack of the last build and item the index of the table's
	// item in it, -1 when the build has no table.
	st   *stack
	item int
}

// newDialogTable creates the table and the splitter on parent. After a
// drag, without a rebuild, arrange places the controls of the dialog and
// size then gives it the height that fits them.
func newDialogTable(t *widget.Theme, parent win32.HWND, arrange, size func()) *dialogTable {
	d := &dialogTable{table: newTable(t, parent, 0), theme: t, arrange: arrange, item: -1}
	d.height = heightOfTable(d.table, false)
	if sp, err := widget.NewSplitter(t, parent, t.Palette.Surface); err == nil {
		sp.OnMove, sp.Fit = d.moved, size
		d.split = sp
	}
	return d
}

// begin starts a build on st: the table and the splitter are shown when
// shown.
func (d *dialogTable) begin(st *stack, shown bool) {
	d.st, d.item = st, -1
	d.show(shown)
	if d.split != nil {
		setShown(d.split.HWND(), shown)
	}
}

// add adds the table, as high as its rows or as dragged, and the splitter
// in the 12-DIP gap below it.
func (d *dialogTable) add(st *stack) {
	d.item = len(st.items)
	st.row(d.height.want(), cell{fill: true, place: func(r win32.Rect) {
		d.top = r.Top
		d.place(r)
	}})
	if d.split == nil {
		st.gap(12)
		return
	}
	st.gap(2)
	st.row(widget.SplitterHeight, cell{hwnd: d.split.HWND(), fill: true})
	st.gap(2)
}

// fit shrinks the table so that a dialog h pixels high fits the screen and
// returns the dialog's new height.
func (d *dialogTable) fit(h int32) int32 {
	if d.st == nil || d.item < 0 {
		return h
	}
	s := d.theme.Scale
	item := &d.st.items[d.item]
	over := h - win32.SystemMetric(win32.SM_CYFULLSCREEN, uint32(s))*9/10
	if cut := min(over, item.height-s.Px(d.height.least())); cut > 0 {
		item.height -= cut
		h -= cut
	}
	return h
}

// moved sets the table's height for the splitter's new top.
func (d *dialogTable) moved(top int32) {
	if d.st == nil || d.item < 0 {
		return
	}
	s := d.theme.Scale
	d.height.drag(top - s.Px(2) - d.top)
	d.st.items[d.item].height = s.Px(d.height.want())
	d.arrange()
	d.height.reached(d.st.items[d.item].height) // as far as it got
}
