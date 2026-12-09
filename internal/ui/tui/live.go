package tui

import (
	"sort"
	"strings"
	"sync"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/ui/tui/termview"
	"github.com/rootmyself/dcraft/internal/ui/tui/visual"
)

// liveState is the TUI side of an attached command or a set of log streams. Its
// output is a terminal screen, not a list of lines: a child writes a prompt with
// no newline, echoes each key and redraws the line, and none of that survives a
// line-buffered reader. The grid in termview keeps the child's cursor and cells,
// and this file lays those rows out in the frame.
//
// A log run may watch several services at once. Each service gets its own grid
// and its own stream, drawn as one tab at a time: the reader compares services
// by switching tabs, and one failing stream never blanks the others.
//
// Nothing here owns stack lifetime: leaving the screen cancels the run context
// and detaches, it never stops a service.
type liveState struct {
	mode core.LiveMode
	// streams are the grids of this screen in tab order. An attached command
	// has exactly one; a log screen has one per selected service, capped by
	// liveMaxTabs.
	streams []*liveStream
	// selected is the tab index the screen draws. It is the only stream the
	// scroll keys move.
	selected int
	// notice is the one state message under the output, such as "중단 중".
	notice string
	// stopping reports that a detach has been requested.
	stopping bool
	// signal wakes the render loop when a stream ends. It is closed on detach
	// before the repaint channel closes, so a feature goroutine that is still
	// reporting an exit cannot send on a closed channel.
	signal *liveSignal
	// once closes the streams exactly once when the run ends.
	once sync.Once
}

// liveStream is one service's grid plus the state of its own process. The
// writer and the exit state are per stream because a log run opens one stream
// per service: one may end while the others keep following.
type liveStream struct {
	// name is the service name, or empty for an attached command.
	name string
	// view is the child's terminal screen.
	view *termview.View
	// writer feeds the grid and signals the repaint.
	writer *liveWriter
	// mu guards the exit state: a feature goroutine records it while the
	// render loop reads it for the tab label.
	mu sync.Mutex
	// done reports that this stream's process has ended on its own.
	done bool
	// err is the failure this stream ended with, empty for a clean exit.
	err string
}

// finish records that the stream's process ended. It is called from the
// feature's own goroutine, so the exit state is written under the lock the tab
// label reads it with.
func (s *liveStream) finish(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.done = true
	if err != nil {
		s.err = err.Error()
	}
}

// state is the exit state the tab label draws.
func (s *liveStream) state() (done bool, err string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.done, s.err
}

// liveMaxTabs is how many log streams one screen may show. A single screen
// compares a handful of services; past that the tabs stop being readable and a
// selection mistake costs more than it saves.
const liveMaxTabs = 4

// liveNotifyCapacity is the repaint signal's buffer. One is enough: the signal
// coalesces a burst of output into a single repaint, and a full buffer means a
// repaint is already pending.
const liveNotifyCapacity = 1

// liveTailRows is how many of the child's screen rows the management view keeps
// as the last output after a detach. It is a memory of what was on screen, not a
// log, so forty rows is plenty.
const liveTailRows = 40

// liveWriter fans the child's bytes into the grid and signals the render loop.
// The signal is non-blocking, so a child that prints faster than the screen
// repaints never waits on the interface.
type liveWriter struct {
	view   *termview.View
	notify chan struct{}
	mu     sync.Mutex
	closed bool
}

func (w *liveWriter) Write(p []byte) (int, error) {
	n, err := w.view.Write(p)
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return n, err
	}
	select {
	case w.notify <- struct{}{}:
	default:
	}
	return n, err
}

// close stops the writer signalling the render loop. The caller closes the
// channel after this returns, so no send can follow the close: a feature
// goroutine may still be writing when its run is cancelled.
func (w *liveWriter) close() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.closed = true
}

// liveSignal is the repaint signal the fanout sends on. The channel itself is
// owned by the screen; the mutex makes a send and the close on detach mutually
// exclusive, because StreamDone runs on a feature goroutine that may still be
// reporting an exit after the screen was released.
type liveSignal struct {
	mu     sync.Mutex
	ch     chan struct{}
	closed bool
}

func newLiveSignal(ch chan struct{}) *liveSignal {
	return &liveSignal{ch: ch}
}

func (s *liveSignal) signal() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	select {
	case s.ch <- struct{}{}:
	default:
	}
}

// close stops the signal before the render loop closes the channel.
func (s *liveSignal) close() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
}

// fanout is the TUI's implementation of core.Fanout: it hands a feature one
// stream per service and records how each stream ended, so a log screen can
// label a finished tab and keep the others running.
type fanout struct {
	// streams are this screen's tabs, snapshotted at setupLive. The feature's
	// goroutine reads this slice, never the model, and the slice never changes
	// after setup: a detach clears the model's reference without touching it.
	streams []*liveStream
	// signal asks the render loop for a repaint after a stream ends.
	signal *liveSignal
	// width and height are the child's terminal size when the run started. The
	// grid follows a later resize on its own, so the size a stream hands out
	// does not need to read the model from a goroutine.
	width  int
	height int
}

func (f *fanout) Stream(label string) core.IO {
	stream := f.stream(label)
	if stream == nil {
		return core.IO{}
	}
	return core.IO{Stdout: stream.writer, Stderr: stream.writer, Width: f.width, Height: f.height}
}

// stream finds the live stream a label names, creating none: setupLive already
// made exactly the tabs the selection declared, in the same order.
func (f *fanout) stream(label string) *liveStream {
	for _, stream := range f.streams {
		if stream.name == label {
			return stream
		}
	}
	return nil
}

func (f *fanout) StreamDone(label string, err error) {
	stream := f.stream(label)
	if stream == nil {
		return
	}
	stream.finish(err)
	// A finished stream repaints once so the tab row states the new state even
	// when the child wrote nothing else.
	f.signal.signal()
}

// setupLive wires a live feature's streams. Both modes get a grid: a log stream
// and an attached command differ in whether the child reads input, not in how
// its output is drawn.
func (m *Model) setupLive(f core.Feature) {
	live, ok := f.(core.LiveFeature)
	if !ok {
		m.req.IO = core.IO{}
		return
	}
	// The screen state exists before the size is measured: the header block is
	// part of the row budget and liveHeaderLines reads the screen kind. Measuring
	// first would size the child's terminal too tall, so a full-screen child would
	// draw under the header and footer.
	ch := make(chan struct{}, liveNotifyCapacity)
	m.liveCh = ch
	m.live = &liveState{mode: live.LiveMode(), signal: newLiveSignal(ch)}

	if live.LiveMode() == core.LiveAttach {
		stream := m.newLiveStream("")
		m.live.streams = []*liveStream{stream}
		// Keys reach the child through the grid's input stream, which is also
		// where the terminal's own replies to the child travel.
		m.req.IO = core.IO{
			Stdin: stream.view.Input(), Stdout: stream.writer, Stderr: stream.writer,
			TTY: true, Width: m.bodyWidth(), Height: m.liveBandRows(),
		}
		return
	}

	// A log screen opens one stream per selected service. The streams are
	// created in name order so a tab's position never depends on selection
	// order, and the feature receives the same labels through the fanout.
	names := logStreamNames(m.req.Services)
	if len(names) == 0 {
		// A log screen normally names its services. A caller that runs one
		// stream without a selection still needs a surface, so it gets one
		// unnamed tab instead of an empty screen.
		names = []string{""}
	}
	streams := make([]*liveStream, 0, len(names))
	for _, name := range names {
		streams = append(streams, m.newLiveStream(name))
	}
	m.live.streams = streams
	m.live.selected = 0
	// A live screen starts at the tail: the newest output is what the reader
	// came to see. Scrolling up stops following until the bottom is reached.
	m.liveTop = 0
	m.liveFollow = true
	// The size and the stream list are snapshotted here: Stream and StreamDone
	// run on the feature's goroutine, so they must never read the model.
	width, height := m.bodyWidth(), m.liveBandRows()
	m.req.IO = core.IO{
		Width: width, Height: height,
		Fanout: &fanout{streams: streams, signal: m.live.signal, width: width, height: height},
	}
	// The single-stream case also fills Stdout/Stderr: a feature that watches
	// one service does not need the fanout, and a plain writer keeps that path
	// the same as before.
	if len(streams) == 1 {
		m.req.IO.Stdout = streams[0].writer
		m.req.IO.Stderr = streams[0].writer
	}
}

// newLiveStream creates one grid sized to the body band. An attach stream owns a
// pseudo-terminal; a log stream is a pipe, so the view applies the terminal
// driver's newline rule itself.
func (m *Model) newLiveStream(name string) *liveStream {
	cols, rows := m.liveGridSize()
	var view *termview.View
	if m.live != nil && m.live.mode == core.LiveAttach {
		view = termview.New(cols, rows)
	} else {
		view = termview.NewPipe(cols, rows)
	}
	return &liveStream{name: name, view: view, writer: &liveWriter{view: view, notify: m.liveCh}}
}

// logStreamNames orders the selected services for the tab row: a name repeated
// twice is one tab, and the order is the name order so the row is predictable.
func logStreamNames(services []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(services))
	for _, raw := range services {
		name := strings.TrimSpace(raw)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	sort.Strings(out)
	if len(out) > liveMaxTabs {
		out = out[:liveMaxTabs]
	}
	return out
}

// liveGridSize is the grid the child draws into: the body region the screen has
// for it, not the whole terminal. A child sized to the full window would draw
// under dcraft's header and footer.
func (m *Model) liveGridSize() (cols, rows int) {
	cols = m.bodyWidth()
	if cols < 1 {
		cols = 80
	}
	rows = m.liveBandRows()
	if rows < 1 {
		rows = 24
	}
	return cols, rows
}

// resizeLive keeps the children's grids the size of the band they are drawn in,
// so a full-screen child such as an editor fills the band and a resize reaches
// it.
func (m *Model) resizeLive() {
	if m.live != nil {
		cols, rows := m.liveGridSize()
		for _, stream := range m.live.streams {
			stream.view.Resize(cols, rows)
		}
		if m.live.mode == core.LiveAttach && m.req.IO.TTY {
			// The grid never shrinks (a shorter buffer would truncate the newest
			// rows), so the recorded size is the grid's, not the window's.
			m.req.IO.Width, m.req.IO.Height = m.live.streams[0].view.Size()
		}
	}
	// The running `up` log is a grid too: a resize must reach it or its lines
	// wrap at the old column count.
	if m.progress != nil && m.progress.view != nil {
		cols := m.bodyWidth()
		if cols < 1 {
			cols = 80
		}
		rows := m.progressLogRows()
		if rows < 1 {
			rows = 8
		}
		m.progress.view.Resize(cols, rows)
	}
}

// closeLive ends the screen: the children's input closes, the grids are released
// and the screen state is cleared. The caller keeps what it wants first.
func (m *Model) closeLive() {
	if m.live == nil {
		return
	}
	m.live.once.Do(func() {
		// Stop the feature goroutines signalling before the channel closes: a
		// feature may still be writing or reporting an exit when its run is
		// cancelled.
		m.live.signal.close()
		for _, stream := range m.live.streams {
			stream.writer.close()
			_ = stream.view.Close()
		}
		if m.liveCh != nil {
			close(m.liveCh)
		}
	})
	m.live = nil
	m.liveCh = nil
}

// currentStream is the stream the screen is drawing: the selected log tab, or
// the single attach stream.
func (m *Model) currentStream() *liveStream {
	if m.live == nil || len(m.live.streams) == 0 {
		return nil
	}
	if m.live.selected < 0 || m.live.selected >= len(m.live.streams) {
		return m.live.streams[0]
	}
	return m.live.streams[m.live.selected]
}

// moveLiveTab moves the log tab selection by delta, wrapping at both ends. It
// never changes an attach screen, which has one stream and forwards tab to the
// child.
func (m *Model) moveLiveTab(delta int) {
	if m.live == nil || m.live.mode == core.LiveAttach || len(m.live.streams) < 2 {
		return
	}
	next := (m.live.selected + delta + len(m.live.streams)) % len(m.live.streams)
	if next == m.live.selected {
		return
	}
	m.live.selected = next
	// Each tab keeps its own window: arriving at a tab starts at its tail.
	m.liveTop = 0
	m.liveFollow = true
}

func tailOrKeep(tail, previous []string) []string {
	if len(tail) > 0 {
		return tail
	}
	return previous
}

// requestFor preserves collected inputs when the same feature is re-run and
// starts every other feature from the caller's target.
func (m *Model) requestFor(f core.Feature) core.Request {
	req := m.req
	if req.Feature != f.Descriptor().Name {
		req = core.Request{Feature: f.Descriptor().Name, Target: m.target}
	}
	req.Target = m.target
	req.Interactive = true
	req.JSON = false
	return req
}

// waitLiveCmd asks for one repaint. The grid is written by the child's own
// goroutine, so the screen learns about new output through this signal rather
// than through a per-line message: a burst of output costs one repaint, not
// hundreds.
func waitLiveCmd(ch chan struct{}) tea.Cmd {
	return func() tea.Msg {
		if _, ok := <-ch; !ok {
			return nil
		}
		return liveTickMsg{}
	}
}

func (m *Model) updateLiveKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// An attached command owns the keyboard. The only key dcraft keeps is the
	// detach chord, because every other key is something a shell or an editor
	// needs: "?" is a character, ctrl+c interrupts the child, tab completes.
	if m.live.mode == core.LiveAttach {
		if msg.String() == "ctrl+]" {
			return m.stopLive(), nil
		}
		if stream := m.currentStream(); stream != nil {
			if bytes := keyBytes(msg); len(bytes) > 0 {
				stream.view.SendText(string(bytes))
			}
		}
		return m, nil
	}
	switch msg.String() {
	case "tab":
		m.moveLiveTab(1)
		return m, nil
	case "shift+tab":
		m.moveLiveTab(-1)
		return m, nil
	case "pgup", "pgdown", "home", "end", "g", "G":
		// The log screen owns these keys: they move the output window and
		// never reach the child (logs has no input stream). A short log that
		// fits ignores them, so q/esc keep their single meaning.
		if m.liveScrolls() {
			m.liveScroll(msg.String())
			return m, nil
		}
	case "q", "esc", "ctrl+c":
		return m.stopLive(), nil
	}
	return m, nil
}

// liveScrolls reports whether the output overflows the band. It is the same
// computation the frame draws, so a key is never advertised by accident.
func (m *Model) liveScrolls() bool {
	stream := m.currentStream()
	if stream == nil {
		return false
	}
	return m.liveViewport().Overflow()
}

// liveScroll moves the output window and records whether the reader is still
// following the tail. Following resumes at the bottom; scrolling up stops it so
// arriving output does not drag the reader away from what they were reading.
func (m *Model) liveScroll(key string) {
	v := m.liveViewport()
	switch key {
	case "pgup":
		v.PgUp()
	case "pgdown":
		v.PgDn()
	case "home", "g":
		v.Home()
	case "end", "G":
		v.End()
	}
	m.liveTop = v.Top
	m.liveFollow = v.Top == v.MaxTop()
}

// stopLive requests cancellation. The engine reports the canceled outcome and
// the screen returns to the management view; services keep running.
func (m *Model) stopLive() *Model {
	if m.live == nil || m.live.stopping {
		return m
	}
	m.live.stopping = true
	m.live.notice = m.text(msgCanceling)
	m.lastLive = m.captureLiveTail()
	if m.runCancel != nil {
		m.runCancel()
	}
	for _, stream := range m.live.streams {
		_ = stream.view.Close()
	}
	return m
}

// captureLiveTail is what the management screen keeps after a detach: the rows
// the child's screen was showing, so the reader keeps the context they left in.
func (m *Model) captureLiveTail() []string {
	stream := m.currentStream()
	if stream == nil {
		return nil
	}
	total := stream.view.Window(0, 0).Total
	start := total - liveTailRows
	if start < 0 {
		start = 0
	}
	// Only the tail is needed, so only the tail is read: the scrollback can hold
	// thousands of rows the panel will never show.
	win := stream.view.Window(start, total)
	palette := m.livePalette()
	out := make([]string, 0, len(win.Rows))
	for _, line := range win.Rows {
		if text := termview.Paint(line.Cells, palette); text != "" {
			out = append(out, text)
		}
	}
	return out
}

// livePalette is the paint decision for the child's cells. A colorless terminal
// gets text only, so NO_COLOR and TERM=dumb keep their no-escape guarantee: the
// child's own colours never smuggle an escape into dcraft's frame.
func (m *Model) livePalette() termview.Palette {
	if !m.theme.Color {
		return nil
	}
	return termview.NewPalette()
}

// liveHeaderLines is the fixed block above the output. It states the screen
// kind and the promise that the service keeps running, then the service, the
// instance and the command. None of these scroll: the context of what is being
// watched stays on screen while the output moves.
func (m *Model) liveHeaderLines() []string {
	if m.live == nil {
		// setupLive measures the band before the screen exists; the header is
		// empty then and the measurement uses the same row count either way.
		return nil
	}
	var state []string
	if m.live.mode == core.LiveAttach {
		// m.text(msgLiveAttached) is the existing attach text; the running-state line
		// repeats the promise the stream sentence carries in one line and adds
		// the detach key, so an attached shell always says how to leave it even
		// when a full-screen child covers the frame's keycaps.
		state = append(state, m.title(m.text(msgLiveAttached)), m.hintText(m.text(msgLiveKeepsRunningAndDetach)))
	} else {
		state = append(state, m.title(m.text(msgLiveStreaming)), m.liveTabRow())
	}
	instance := m.text(msgLiveAllInstances)
	if index := strings.TrimSpace(m.req.Options["index"]); index != "" {
		instance = "#" + index
	}
	return append(state,
		m.text(msgLiveService)+": "+m.serviceScopeText(m.req.Services),
		m.text(msgLiveInstance)+": "+instance,
		m.text(msgLiveCommand)+": "+m.liveCommandText(),
	)
}

// liveTabRow is the one-line tab strip: every selected service in name order,
// the current one marked, and a finished stream labelled so the reader knows why
// it stopped moving. With one service the row is the service name alone, so a
// single-service screen keeps its former shape.
func (m *Model) liveTabRow() string {
	if m.live == nil || len(m.live.streams) == 0 {
		return ""
	}
	parts := make([]string, 0, len(m.live.streams))
	for i, stream := range m.live.streams {
		label := stream.name
		done, err := stream.state()
		switch {
		case err != "":
			label += m.text(msgLiveTabFailed)
		case done:
			label += m.text(msgLiveTabDone)
		}
		if i == m.live.selected {
			parts = append(parts, m.theme.Bold(visual.TokenAccent, "["+label+"]"))
			continue
		}
		parts = append(parts, m.hintText(" "+label+" "))
	}
	return strings.Join(parts, " ")
}

// liveCommandText names what is running: the attached argv when the screen
// forwards keys, otherwise the feature's own command name. It never invents a
// flag the caller did not ask for.
func (m *Model) liveCommandText() string {
	if len(m.req.Args) > 0 {
		return strings.Join(m.req.Args, " ")
	}
	if m.active != nil {
		return m.active.Descriptor().Name
	}
	return m.req.Feature
}

// liveNoticeLines is the stopping message below the output. It is part of the
// layout budget so it can never push the band past the frame.
func (m *Model) liveNoticeLines() []string {
	if m.live == nil || m.live.notice == "" {
		return nil
	}
	return []string{"", m.noticeText(m.live.notice)}
}

// liveFixedRows is how many body rows the live screen spends before the output
// band: the optional navigation row, the title block, the header block and its
// blank separator.
func (m *Model) liveFixedRows() int {
	rows := 0
	if m.navLine() != "" {
		rows++
	}
	rows += m.titleRows()
	rows += len(m.liveHeaderLines()) + 1
	return rows
}

// liveBandRows is how many rows are available for the output, the position row
// and the notice together: everything the body has left after the fixed header.
// A zero result means no WindowSizeMsg has arrived yet.
func (m *Model) liveBandRows() int {
	budget := m.bodyBudget()
	if budget <= 0 {
		return 0
	}
	available := budget - m.liveFixedRows() - len(m.liveNoticeLines())
	if available < 1 {
		available = 1
	}
	return available
}

// liveViewport is the output window: the band, minus the position row when it is
// shown. Following is applied last so the window reaches the final line instead
// of stopping one short.
func (m *Model) liveViewport() visual.Viewport {
	stream := m.currentStream()
	if stream == nil {
		return visual.Viewport{}
	}
	return m.liveViewportOf(stream.view.Window(0, 0).Total)
}

// liveRowCount is how many rows the current grid holds, read without
// materialising them so a key handler that only needs the window never pays for
// the rows.
func (m *Model) liveRowCount() int {
	stream := m.currentStream()
	if stream == nil {
		return 0
	}
	return stream.view.Window(0, 0).Total
}

// liveViewportOf is the one window computation over a given total. The layout
// pass reads the total once and draws a window of the same grid, so the counter,
// the drawn rows and the keys cannot describe different moments.
func (m *Model) liveViewportOf(total int) visual.Viewport {
	if m.live == nil || m.currentStream() == nil {
		return visual.Viewport{}
	}
	height := m.liveBandRows()
	if height <= 0 {
		// Unknown size: nothing is off screen yet, and the next WindowSizeMsg
		// reflows it.
		return visual.Viewport{Height: total, Total: total}
	}
	if total > height {
		// The indicator gets its own row instead of covering the last output
		// line: a covered line would be unreachable at the bottom.
		height--
	}
	if height < 1 {
		height = 1
	}
	v := visual.Viewport{Top: m.liveTop, Height: height, Total: total}.Clamp()
	if m.liveFollow {
		v.End()
	}
	return v
}

// livePositionRow is the one-row position indicator directly above the keycap
// footer: `46-59/60` on the left and the keys that move it on the right. It is
// empty when everything fits, so a short screen costs no row.
func (m *Model) livePositionRow(v visual.Viewport) string {
	if !v.Overflow() {
		return ""
	}
	left := v.Counter()
	right := m.text(msgLiveScrollKeys)
	if m.live.mode == core.LiveAttach {
		// Every key belongs to the child here; naming the TUI's scroll keys
		// would promise something the screen does not do.
		right = ""
	}
	width := m.bodyWidth()
	if width <= 0 {
		if right == "" {
			return left
		}
		return left + "  " + right
	}
	if right == "" {
		return m.hintText(left)
	}
	gap := width - visual.Width(left) - visual.Width(right)
	if gap < 1 {
		gap = 1
	}
	return m.hintText(left) + strings.Repeat(" ", gap) + m.hintText(right)
}

// liveLayout is the live screen: fixed header, the child's screen, position row
// and the stopping notice. It is one layout pass; the keys and the indicator use
// liveViewport too, so what is drawn and what PgUp moves cannot disagree.
//
// The position row sits flush above the keycap footer, not directly under the
// output: it is the last thing before the keys, where a status line belongs, and
// a short screen leaves it in the same place instead of floating mid-screen.
func (m *Model) liveLayout() bodyLayout {
	vp := m.liveViewportOf(m.liveRowCount())
	header := m.liveHeaderLines()
	notice := m.liveNoticeLines()
	position := m.livePositionRow(vp)

	lines := make([]string, 0, m.liveFixedRows()+vp.Visible()+len(notice)+2)
	if nav := m.navLine(); nav != "" {
		lines = append(lines, nav)
	}
	if title := m.screenTitle(); title != "" {
		// The position lives on its own row above the footer, so the title
		// stays a title instead of also being a counter.
		lines = append(lines, m.titleRow(title, ""), "")
	}
	lines = append(lines, header...)
	lines = append(lines, "")

	lines = append(lines, m.liveOutputRows(vp)...)

	if position != "" {
		// Pad the gap so the position and the notice are the final body rows.
		// The frame fills leftover rows with blanks anyway; doing it here puts
		// the indicator where the reader looks for it.
		if budget := m.bodyBudget(); budget > 0 {
			for len(lines)+len(notice)+1 < budget {
				lines = append(lines, "")
			}
		}
		lines = append(lines, position)
	}
	lines = append(lines, notice...)

	m.liveTop = vp.Top
	return bodyLayout{lines: lines, viewport: vp, scrolls: vp.Overflow()}
}

// liveOutputRows draws the window's rows from the current child's grid. The
// cursor is painted into the cell it sits on when the child still shows it, so
// the reader can see where typing will land; a full-screen child that hides it
// keeps its own highlight.
func (m *Model) liveOutputRows(vp visual.Viewport) []string {
	stream := m.currentStream()
	if stream == nil {
		return nil
	}
	start, end := vp.Window()
	// One snapshot carries the rows and the caret, so a write cannot move the
	// caret onto a row from a different moment than the cells drawn.
	win := stream.view.Window(start, end)
	palette := m.livePalette()
	// Only an attached command has a caret, and only a painted screen can show
	// one: the inversion is an escape, and NO_COLOR promises none.
	cursorLine, cursorX := -1, 0
	if m.live.mode == core.LiveAttach && palette != nil {
		cursorLine, cursorX = win.CursorRow, win.CursorX
	}

	width := m.bodyWidth()
	out := make([]string, 0, len(win.Rows))
	for i, line := range win.Rows {
		cells := line.Cells
		if start+i == cursorLine {
			cells = withCursorAt(cells, cursorX)
		}
		row := termview.Paint(cells, palette)
		// The scrolling band carries the approved one-cell gutter. The child
		// drew to the full grid width, so the last cell is what the gutter
		// takes; the row is cut with the explicit marker instead of widening.
		if width > 1 && vp.Overflow() {
			row = visual.Fit(row, width-1, m.theme.Glyphs.Ell)
		}
		out = append(out, row)
	}
	if width > 1 && vp.Overflow() && len(out) > 0 {
		gutter := visual.Scrollbar(m.theme, len(out), vp.Top, vp.Visible(), vp.Total)
		for i := range out {
			cell := " "
			if i < len(gutter) {
				cell = gutter[i]
			}
			out[i] += cell
		}
	}
	return out
}

// withCursorAt inverts the cell at x, so a shell prompt shows where typing
// lands. A colorless terminal never reaches here: the inversion is an escape
// sequence, and NO_COLOR promises none.
func withCursorAt(cells []termview.Cell, x int) []termview.Cell {
	// A wide rune owns a cell plus a placeholder that draws nothing. Inverting
	// the placeholder would have to materialise a space, making the row one cell
	// wider than the grid, so the caret belongs on the rune.
	if x > 0 && x < len(cells) && cells[x].Width == 0 {
		x--
	}
	if x < 0 || x >= len(cells) {
		return cells
	}
	out := append([]termview.Cell{}, cells...)
	out[x].Color.Attrs ^= termview.AttrReverse
	return out
}

// keyBytes converts a Bubble Tea key to the bytes a terminal would send. It
// covers printable input, editing and navigation; unmapped keys are dropped.
func keyBytes(msg tea.KeyMsg) []byte {
	switch msg.Type {
	case tea.KeyRunes:
		return []byte(string(msg.Runes))
	case tea.KeySpace:
		return []byte(" ")
	case tea.KeyEnter:
		return []byte("\r")
	case tea.KeyTab:
		return []byte("\t")
	case tea.KeyBackspace:
		return []byte{0x7f}
	case tea.KeyEsc:
		return []byte{0x1b}
	case tea.KeyUp:
		return []byte("\x1b[A")
	case tea.KeyDown:
		return []byte("\x1b[B")
	case tea.KeyRight:
		return []byte("\x1b[C")
	case tea.KeyLeft:
		return []byte("\x1b[D")
	case tea.KeyHome:
		return []byte("\x1b[H")
	case tea.KeyEnd:
		return []byte("\x1b[F")
	case tea.KeyDelete:
		return []byte("\x1b[3~")
	case tea.KeyPgUp:
		return []byte("\x1b[5~")
	case tea.KeyPgDown:
		return []byte("\x1b[6~")
	case tea.KeyShiftTab:
		return []byte("\x1b[Z")
	case tea.KeyShiftUp:
		return []byte("\x1b[1;2A")
	case tea.KeyShiftDown:
		return []byte("\x1b[1;2B")
	case tea.KeyShiftRight:
		return []byte("\x1b[1;2C")
	case tea.KeyShiftLeft:
		return []byte("\x1b[1;2D")
	case tea.KeyF1:
		return []byte("\x1bOP")
	case tea.KeyF2:
		return []byte("\x1bOQ")
	case tea.KeyF3:
		return []byte("\x1bOR")
	case tea.KeyF4:
		return []byte("\x1bOS")
	case tea.KeyF5:
		return []byte("\x1b[15~")
	case tea.KeyF6:
		return []byte("\x1b[17~")
	case tea.KeyF7:
		return []byte("\x1b[18~")
	case tea.KeyF8:
		return []byte("\x1b[19~")
	case tea.KeyF9:
		return []byte("\x1b[20~")
	case tea.KeyF10:
		return []byte("\x1b[21~")
	case tea.KeyF11:
		return []byte("\x1b[23~")
	case tea.KeyF12:
		return []byte("\x1b[24~")
	}
	s := msg.String()
	if len(s) == 6 && strings.HasPrefix(s, "ctrl+") {
		ch := s[5]
		if ch >= 'a' && ch <= 'z' {
			return []byte{ch - 'a' + 1}
		}
	}
	return nil
}
