package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"

	"github.com/kwrkb/asql/internal/db"
	"github.com/kwrkb/asql/internal/db/dbutil"
	"github.com/kwrkb/asql/internal/ui/table"
)

const minWidthForCompare = 80

var diffCellStyle = lipgloss.NewStyle().
	Foreground(keywordColor).
	Bold(true)

// focusedTableStyles returns table styles with the focused (selected row) highlight.
func focusedTableStyles() table.Styles {
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(panelBorder).
		BorderBottom(true).
		Bold(true).
		Foreground(accentColor)
	s.Selected = s.Selected.
		Foreground(textColor).
		Background(lipgloss.Color("#1D4ED8")).
		Bold(false)
	s.Cell = s.Cell.Foreground(textColor)
	return s
}

// unfocusedTableStyles returns table styles without the selected row highlight.
func unfocusedTableStyles() table.Styles {
	s := focusedTableStyles()
	s.Selected = s.Selected.
		Background(lipgloss.Color("#334155")).
		Foreground(mutedTextColor)
	return s
}

// pinnedPane holds a snapshot of a query result for side-by-side comparison.
type pinnedPane struct {
	result        db.QueryResult
	connName      string
	table         table.Model
	displayRows   []table.Row
	displayKinds  [][]db.Kind // Kinds in displayRows order; nil when the result has none
	colWidths     []int
	colCursor     int
	colOffset     int
	sortCol       int
	sortDir       sortOrder
	lastVisStart  int
	lastVisEnd    int
	lastColCursor int // colCursor at last rebuild (header highlight follows it)
	viewportDirty bool
}

// pinCurrentResult creates a pinnedPane from the current active result.
func (m *model) pinCurrentResult() *pinnedPane {
	if len(m.lastResult.Columns) == 0 {
		return nil
	}

	// Clone the table model — starts unfocused since right pane gets initial focus
	tbl := table.New(
		table.WithColumns([]table.Column{{Title: "Result", Width: 30}}),
		table.WithRows([]table.Row{{"pinned"}}),
		table.WithFocused(false),
		table.WithHeight(m.table.Height()),
	)
	tbl.SetStyles(unfocusedTableStyles())

	// Copy displayRows. displayKinds is shared, not copied: nothing writes
	// into it, every re-sort builds a new slice.
	rows := make([]table.Row, len(m.displayRows))
	copy(rows, m.displayRows)

	// Copy colWidths
	widths := make([]int, len(m.cachedColWidths))
	copy(widths, m.cachedColWidths)

	// result is the unsorted snapshot: togglePinnedSort writes its output to
	// displayRows and never back into result.Rows, so result.Kinds stays
	// aligned with result.Rows. Anything reading Kinds here must index by
	// result.Rows position, not by displayRows position.
	//
	// connName is where the result came from, not where the next query goes:
	// a connection switch keeps lastResult but moves ActiveName, so labelling
	// with the latter would file A's rows under B.
	return &pinnedPane{
		result:        m.lastResult,
		connName:      m.lastConn,
		table:         tbl,
		displayRows:   rows,
		displayKinds:  m.displayKinds,
		colWidths:     widths,
		colCursor:     m.colCursor,
		colOffset:     m.colOffset,
		sortCol:       m.sortCol,
		sortDir:       m.sortDir,
		viewportDirty: true,
	}
}

// focusComparePane routes key input to pane (0 = pinned, 1 = active). The
// table's focus flag moves with the styles: j/k call MoveDown/MoveUp on the
// pinned table directly, but PgUp/PgDn go through table.Update, which drops
// every key while the table is unfocused. A switch that only restyled the
// panes left the page keys dead on the left side.
func (m *model) focusComparePane(pane int) {
	m.comparePane = pane
	if pane == 0 {
		m.pinned.table.Focus()
		m.pinned.table.SetStyles(focusedTableStyles())
		m.table.Blur()
		m.table.SetStyles(unfocusedTableStyles())
	} else {
		m.pinned.table.Blur()
		m.pinned.table.SetStyles(unfocusedTableStyles())
		m.table.Focus()
		m.table.SetStyles(focusedTableStyles())
	}
	m.pinned.viewportDirty = true
	m.viewportDirty = true
}

// closeCompare drops the pinned pane and hands key input back to the active
// table, which focusComparePane may have blurred.
func (m *model) closeCompare(status string) {
	if m.mode == detailMode && m.detailOnPinned() {
		// The row DETAIL shows goes with the pane; falling through to the
		// active result would show a different row under the same cursor.
		m.mode = normalMode
	}
	m.pinned = nil
	m.comparePane = 0
	m.table.Focus()
	m.table.SetStyles(focusedTableStyles())
	m.setStatus(status, false)
	m.viewportDirty = true
}

// comparePaneWidth returns the width for each pane in side-by-side mode.
func (m *model) comparePaneWidth() int {
	return m.fullContentWidth() / 2
}

func (m *model) compareRowCounts() (left, right int) {
	if m.pinned == nil {
		return 0, len(m.lastResult.Rows)
	}
	return len(m.pinned.result.Rows), len(m.lastResult.Rows)
}

func (m *model) compareStatusSummary() string {
	left, right := m.compareRowCounts()
	return fmt.Sprintf("Compare rows left:%d right:%d diff:%+d", left, right, right-left)
}

// cellClass is the part of a cell's Kind that its display string cannot show.
// NULL and an empty value are drawn as sentinels a text value can also hold
// ("NULL", `""`), and a blob as hex a text value can also hold, so those three
// are told apart. Text, integer and float are not: a value reading "1" is the
// same observation whether one database typed it INTEGER and the other TEXT,
// and flagging that would make every cross-database compare light up.
type cellClass uint8

const (
	cellPlain cellClass = iota
	cellNull
	cellEmpty
	cellBlob
)

func classOf(k db.Kind) cellClass {
	switch k {
	case db.KindNull:
		return cellNull
	case db.KindEmpty:
		return cellEmpty
	case db.KindBlob:
		return cellBlob
	default:
		return cellPlain
	}
}

// diffSide is one pane's rows as cellDiffAt sees them. count is the number of
// real rows: rows may hold a "(no rows)" sentinel beyond it. kinds runs
// parallel to rows and is nil when the result carries none.
type diffSide struct {
	rows  []table.Row
	kinds [][]db.Kind
	count int
}

// kindAt reports the kind of a displayed cell, and false when this side has
// no kind for it.
func (s diffSide) kindAt(row, col int) (db.Kind, bool) {
	if row >= len(s.kinds) || col >= len(s.kinds[row]) {
		return 0, false
	}
	return s.kinds[row][col], true
}

// cellDiffAt compares a single cell by row/column index between two panes.
// Rows are aligned by position (same index), not by key.
func cellDiffAt(rowIdx, colIdx int, self, other diffSide) bool {
	if rowIdx < 0 || colIdx < 0 {
		return false
	}
	// No backing row (e.g. "(no rows)" sentinel): don't highlight.
	if rowIdx >= self.count {
		return false
	}

	selfRow := self.rows[rowIdx]
	selfHas := colIdx < len(selfRow)

	// Other side has no row at this index: highlight existing cells only.
	if rowIdx >= other.count {
		return selfHas
	}

	otherRow := other.rows[rowIdx]
	otherHas := colIdx < len(otherRow)
	if selfHas != otherHas {
		return selfHas
	}
	if !selfHas {
		return false
	}
	if selfRow[colIdx] != otherRow[colIdx] {
		return true
	}
	// Same display string. Only when both sides know the kind can they be
	// told apart — SQL NULL against the text "NULL", say. A side without
	// kinds gives no evidence either way, and guessing would highlight cells
	// that may well be equal.
	sk, sok := self.kindAt(rowIdx, colIdx)
	ok, ook := other.kindAt(rowIdx, colIdx)
	return sok && ook && classOf(sk) != classOf(ok)
}

func (m *model) activeCellDiff(rowIdx, colIdx int) bool {
	if m.pinned == nil {
		return false
	}
	return cellDiffAt(rowIdx, colIdx, m.activeDiffSide(), m.pinned.diffSide())
}

func (m *model) pinnedCellDiff(rowIdx, colIdx int) bool {
	if m.pinned == nil {
		return false
	}
	return cellDiffAt(rowIdx, colIdx, m.pinned.diffSide(), m.activeDiffSide())
}

func (m *model) activeDiffSide() diffSide {
	return diffSide{rows: m.displayRows, kinds: m.displayKinds, count: len(m.lastResult.Rows)}
}

func (p *pinnedPane) diffSide() diffSide {
	return diffSide{rows: p.displayRows, kinds: p.displayKinds, count: len(p.result.Rows)}
}

// pinnedVisibleColumnRange returns the visible column range for the pinned pane.
func (p *pinnedPane) visibleColumnRange(availWidth int) (int, int) {
	if len(p.colWidths) == 0 {
		return 0, 0
	}
	available := availWidth - 8
	start := p.colOffset
	if start >= len(p.colWidths) {
		start = 0
	}
	if available <= 0 {
		return start, min(start+1, len(p.colWidths))
	}
	sum := 0
	for i := start; i < len(p.colWidths); i++ {
		w := min(p.colWidths[i], available) + 1
		if sum+w > available && i > start {
			return start, i
		}
		sum += w
	}
	return start, len(p.colWidths)
}

// adjustColOffset ensures colCursor is within the visible window for pinned pane.
// Like model.adjustColOffset, it marks the pane dirty only when the offset
// actually moves, so the rebuild-skip cache stays effective.
func (p *pinnedPane) adjustColOffset(availWidth int) {
	prev := p.colOffset
	if p.colCursor < p.colOffset {
		p.colOffset = p.colCursor
	}
	_, visEnd := p.visibleColumnRange(availWidth)
	for p.colCursor >= visEnd && p.colOffset < len(p.colWidths)-1 {
		p.colOffset++
		_, visEnd = p.visibleColumnRange(availWidth)
	}
	if p.colOffset != prev {
		p.viewportDirty = true
	}
}

// togglePinnedSort toggles sort on the pinned pane.
func (m *model) togglePinnedSort() {
	p := m.pinned
	if p.colCursor == p.sortCol {
		switch p.sortDir {
		case sortNone:
			p.sortDir = sortAsc
		case sortAsc:
			p.sortDir = sortDesc
		case sortDesc:
			p.sortDir = sortNone
		}
	} else {
		p.sortCol = p.colCursor
		p.sortDir = sortAsc
	}
	// Re-sort and rebuild displayRows, with the kinds in the same order.
	sorted, kinds := p.result.Rows, p.result.Kinds
	if order := sortedOrder(p.result.Rows, p.sortCol, p.sortDir); order != nil {
		sorted, kinds = permute(sorted, order), permute(kinds, order)
	}
	p.displayKinds = kinds
	p.displayRows = make([]table.Row, 0, len(sorted))
	for _, row := range sorted {
		p.displayRows = append(p.displayRows, table.Row(row))
	}
	if len(p.displayRows) == 0 {
		sentinel := make(table.Row, len(p.result.Columns))
		sentinel[0] = "(no rows)"
		p.displayRows = []table.Row{sentinel}
	}
	p.table.GotoTop()
	p.viewportDirty = true
	// The active pane's diff highlighting compares against the pinned rows,
	// which just changed order.
	m.viewportDirty = true
}

// syncPinnedTable rebuilds the pinned pane's table for the given width/height.
func (m *model) syncPinnedTable(paneWidth, paneHeight int) {
	p := m.pinned
	if p == nil || len(p.result.Columns) == 0 {
		return
	}

	p.adjustColOffset(paneWidth)
	visStart, visEnd := p.visibleColumnRange(paneWidth)

	rebuildNeeded := visStart != p.lastVisStart || visEnd != p.lastVisEnd ||
		p.colCursor != p.lastColCursor || p.viewportDirty
	if !rebuildNeeded {
		return
	}

	selectedStyle := lipgloss.NewStyle().Reverse(true)
	columns := make([]table.Column, 0, visEnd-visStart)
	for i := visStart; i < visEnd; i++ {
		header := sanitize(p.result.Columns[i])
		if i < len(p.result.ColumnTypes) && p.result.ColumnTypes[i] != "" {
			shortType := dbutil.ShortenTypeName(sanitize(p.result.ColumnTypes[i]))
			header = header + " " + typeStyle.Render(shortType)
		}
		if i == p.sortCol && p.sortDir != sortNone {
			header += sortIndicator(p.sortDir)
		}
		if m.comparePane == 0 && i == p.colCursor {
			header = selectedStyle.Render(header)
		}
		columns = append(columns, table.Column{Title: header, Width: min(p.colWidths[i], max(paneWidth-8, 1))})
	}

	rows := make([]table.Row, 0, len(p.displayRows))
	for rowIdx, row := range p.displayRows {
		windowed := make(table.Row, 0, visEnd-visStart)
		for i := visStart; i < visEnd; i++ {
			if i < len(row) {
				cell := sanitize(row[i])
				if m.pinnedCellDiff(rowIdx, i) {
					cell = diffCellStyle.Render(cell)
				}
				windowed = append(windowed, cell)
			} else {
				windowed = append(windowed, "")
			}
		}
		rows = append(rows, windowed)
	}

	cursor := p.table.Cursor()
	p.table.SetRows([]table.Row{})
	p.table.SetColumns(columns)
	p.table.SetRows(rows)
	p.table.SetCursor(cursor)
	p.table.SetHeight(max(paneHeight-4, 3))
	p.lastVisStart = visStart
	p.lastVisEnd = visEnd
	p.lastColCursor = p.colCursor
	p.viewportDirty = false
}

func (m *model) syncCompareTables() {
	if m.pinned == nil {
		return
	}
	m.syncPinnedTable(m.comparePaneWidth(), max(m.resultsHeight()-1, 0))
}

// renderCompareView renders side-by-side panels.
func (m *model) renderCompareView() string {
	paneWidth := m.comparePaneWidth()
	paneHeight := max(m.resultsHeight()-1, 0) // subtract 1 for label row; resultsHeight can be 0

	focusedBorder := lipgloss.Color("#38BDF8") // accentColor
	unfocusedBorder := panelBorder

	// Left pane (pinned)
	leftBorderColor := unfocusedBorder
	if m.comparePane == 0 {
		leftBorderColor = focusedBorder
	}
	leftLabel := sanitize(m.pinned.connName)
	if leftLabel == "" {
		leftLabel = "pinned"
	}
	leftPanel := framedPanel(m.pinned.table.View(), paneWidth, paneHeight, leftBorderColor)

	// Right pane (active)
	rightBorderColor := unfocusedBorder
	if m.comparePane == 1 {
		rightBorderColor = focusedBorder
	}
	rightPanel := framedPanel(m.table.View(), paneWidth, paneHeight, rightBorderColor)

	// Label above each pane
	leftRows, rightRows := m.compareRowCounts()
	leftLabelStr := lipgloss.NewStyle().
		Width(paneWidth).
		Foreground(accentColor).
		Background(appBackground).
		Align(lipgloss.Center).
		Render(fmt.Sprintf("[%s rows:%d]", leftLabel, leftRows))
	// Same rule as the pinned side: the label names the connection that
	// produced lastResult. The status bar already shows where the next query
	// will run.
	rightLabel := sanitize(m.lastConn)
	if rightLabel == "" {
		rightLabel = "active"
	}
	rightLabelStr := lipgloss.NewStyle().
		Width(paneWidth).
		Foreground(accentColor).
		Background(appBackground).
		Align(lipgloss.Center).
		Render(fmt.Sprintf("[%s rows:%d]", rightLabel, rightRows))

	labels := lipgloss.JoinHorizontal(lipgloss.Top, leftLabelStr, rightLabelStr)
	panels := lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel)

	return lipgloss.JoinVertical(lipgloss.Left, labels, panels)
}
