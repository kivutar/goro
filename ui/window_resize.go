package ui

import (
	"image"

	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
	"github.com/kivutar/goro/client"
	"github.com/kivutar/goro/config"
	"github.com/kivutar/goro/input"
	"github.com/kivutar/goro/ui/rotheme"
)

// windowResizeHandleSize matches the classic client's 16x16 UIResizer, placed
// in the window's bottom-right corner.
const windowResizeHandleSize = 16

// windowGrid is a cell count of a window resized in whole grid cells.
type windowGrid struct {
	cols, rows int
}

// windowGridSpec is a grid-resizable window's cell size, bounds and default
// size. The bounds come from the classic client's resize message handler for
// the window.
type windowGridSpec struct {
	cell             int
	minCols, maxCols int
	minRows, maxRows int
	initial          windowGrid
}

func (s windowGridSpec) clamp(grid windowGrid) windowGrid {
	return windowGrid{
		cols: clampWindowInt(grid.cols, s.minCols, s.maxCols),
		rows: clampWindowInt(grid.rows, s.minRows, s.maxRows),
	}
}

// growth is how far a grid has grown past the default size, in pixels.
func (s windowGridSpec) growth(grid windowGrid) image.Point {
	return image.Pt((grid.cols-s.initial.cols)*s.cell, (grid.rows-s.initial.rows)*s.cell)
}

// chatWindowGrid has the resize bounds UIWhisperWnd and UIChatRoomWnd share:
// 280 to 504 wide and 120 to 376 tall in 32-pixel steps, from their default
// 280x120. A grid unit here is one 32-pixel step past the default size.
var chatWindowGrid = windowGridSpec{
	cell:    32,
	minCols: 1, maxCols: 8,
	minRows: 1, maxRows: 9,
	initial: windowGrid{cols: 1, rows: 1},
}

// chatWindowExtraRunes is how many more characters fit on a line of a chat
// window grown past its default width: about five per 32-pixel step.
func chatWindowExtraRunes(grid windowGrid) int {
	return chatWindowGrid.growth(grid).X * 5 / chatWindowGrid.cell
}

// size is the grid in use: the player's choice, or the default before one.
func (s windowGridSpec) size(chosen windowGrid) windowGrid {
	if chosen == (windowGrid{}) {
		return s.initial
	}
	return chosen
}

// restored is the choice a saved size stands for, clamped to the bounds.
func (s windowGridSpec) restored(saved config.WindowGridSize) windowGrid {
	if !saved.Set {
		return windowGrid{}
	}
	return s.clamp(windowGrid{cols: saved.Cols, rows: saved.Rows})
}

// savedGridSize is the setting for a chosen grid; unset keeps the default.
func savedGridSize(chosen windowGrid) config.WindowGridSize {
	if chosen == (windowGrid{}) {
		return config.WindowGridSize{}
	}
	return config.WindowGridSize{Cols: chosen.cols, Rows: chosen.rows, Set: true}
}

// windowGridOwner is the window type that rebuilds itself for a new grid.
type windowGridOwner interface {
	gridSize() windowGrid
	resizeGrid(windowGrid)
}

// windowResizer lets the bottom-right corner resize a window in whole cells.
// Like the title-bar drag, it follows the pointer from Window.Update: each
// size change rebuilds the window's widgets, which would drop a widget's
// pointer capture partway through the drag.
type windowResizer struct {
	spec  windowGridSpec
	owner windowGridOwner
}

type windowResizeDrag struct {
	active         bool
	startX, startY int
	start          windowGrid
}

// setGridResizer makes the window resizable from its bottom-right corner.
// Owners call it whenever they ensure their window: EnsureWindow resets the
// window, and a map change copies it, so the owner must be the current copy.
// Storing an interface value does not allocate.
func (w *Window) setGridResizer(spec windowGridSpec, owner windowGridOwner) {
	w.resizer = windowResizer{spec: spec, owner: owner}
}

// resizeFrame changes the size of an open window in place. Keeping the
// published overlay avoids rebuilding the UI root during a drag.
func (w *Window) resizeFrame(ctx client.Context, width, height int) {
	if w.width == width && w.height == height {
		return
	}
	w.width, w.height = width, height
	if overlay := w.positionedOverlay(); overlay != nil {
		damage := overlay.setFrame(w.x, w.y, width, height)
		invalidateWindowLayout(ctx)
		invalidateWindowRect(ctx, damage)
	}
}

// resizeGrip is the corner handle; a press on it starts a resize drag.
func (w *Window) resizeGrip() widget.Widget {
	return newResizeGrip(func(x, y int) { w.beginResize(w.ctx, x, y) })
}

// resizeGripBar is a bottom strip holding the corner grip, for windows
// without a footer.
func (w *Window) resizeGripBar() widget.Widget {
	return primitives.HBox(
		primitives.Expanded(primitives.Box()),
		w.resizeGrip(),
	).
		Height(windowResizeHandleSize).
		Background(rotheme.Default.Colors.WindowBody)
}

// beginResize starts a drag from the pointer's screen position.
func (w *Window) beginResize(ctx client.Context, x, y int) {
	if w.resizer.owner == nil {
		return
	}
	w.Raise(ctx)
	w.resizeDrag = windowResizeDrag{
		active: true,
		startX: x,
		startY: y,
		start:  w.resizer.owner.gridSize(),
	}
	setWindowResizeOwner(ctx, w.published)
}

// updateResize follows a resize drag until the button is released.
func (w *Window) updateResize(ctx client.Context) {
	if w.resizer.owner == nil || !ctx.Input.MousePressed(input.MouseButtonLeft) {
		w.endResize(ctx)
		return
	}
	spec := w.resizer.spec
	// Integer division truncates toward zero, so either direction needs a
	// whole cell of travel before the size changes, as in the classic client.
	next := spec.clamp(windowGrid{
		cols: w.resizeDrag.start.cols + (ctx.Input.MouseX-w.resizeDrag.startX)/spec.cell,
		rows: w.resizeDrag.start.rows + (ctx.Input.MouseY-w.resizeDrag.startY)/spec.cell,
	})
	if next != w.resizer.owner.gridSize() {
		w.resizer.owner.resizeGrid(next)
		setWindowResizeOwner(ctx, w.published)
	}
}

func (w *Window) endResize(ctx client.Context) {
	if !w.resizeDrag.active {
		return
	}
	w.resizeDrag = windowResizeDrag{}
	setWindowResizeOwner(ctx, nil)
}

// otherWindowResizing keeps windows under the pointer from consuming the
// frame while another window follows a resize drag.
// Without a held button no drag can continue, so an owner whose window
// stopped updating (closed by a mode change, say) cannot block the UI.
func otherWindowResizing(ctx client.Context, w *Window) bool {
	manager, ok := ctx.UIManager.(*Manager)
	if !ok || manager.resizeOwner == nil || manager.resizeOwner == w.published {
		return false
	}
	if ctx.Input == nil || !ctx.Input.MousePressed(input.MouseButtonLeft) {
		manager.resizeOwner = nil
		return false
	}
	return true
}

func setWindowResizeOwner(ctx client.Context, root widget.Widget) {
	if manager, ok := ctx.UIManager.(*Manager); ok {
		manager.resizeOwner = root
	}
}

// resizeGrip draws the corner handle and shows the resize cursor on hover.
// A press starts the drag, which Window.Update then follows.
type resizeGrip struct {
	widget.WidgetBase
	onPress func(x, y int)
}

func newResizeGrip(onPress func(x, y int)) *resizeGrip {
	g := &resizeGrip{onPress: onPress}
	g.SetVisible(true)
	g.SetEnabled(true)
	return g
}

// The grip may be stretched taller, as in a footer row; its handle stays in
// the bottom 16 pixels.
func (g *resizeGrip) Layout(_ widget.Context, constraints geometry.Constraints) geometry.Size {
	size := constraints.Constrain(geometry.Sz(windowResizeHandleSize, windowResizeHandleSize))
	g.SetBounds(geometry.FromPointSize(g.Position(), size))
	return size
}

func (g *resizeGrip) Draw(_ widget.Context, canvas widget.Canvas) {
	b := g.Bounds()
	color := rotheme.Default.Colors.MutedText
	// Three diagonal strokes toward the corner, the usual resize grip.
	for _, inset := range []float32{4, 8, 12} {
		canvas.DrawLine(
			geometry.Pt(b.Max.X-3, b.Max.Y-3-inset),
			geometry.Pt(b.Max.X-3-inset, b.Max.Y-3),
			color, 1,
		)
	}
}

func (g *resizeGrip) Event(ctx widget.Context, e event.Event) bool {
	mouse, ok := e.(*event.MouseEvent)
	if !ok {
		return false
	}
	b := g.Bounds()
	handle := geometry.NewRect(b.Max.X-windowResizeHandleSize, b.Max.Y-windowResizeHandleSize, windowResizeHandleSize, windowResizeHandleSize)
	if mouse.MouseType != event.MouseLeave && !handle.Contains(mouse.Position) {
		ctx.SetCursor(widget.CursorDefault)
		return false
	}
	switch mouse.MouseType {
	case event.MouseEnter, event.MouseMove:
		ctx.SetCursor(widget.CursorResizeNWSE)
	case event.MouseLeave:
		ctx.SetCursor(widget.CursorDefault)
	case event.MousePress:
		if mouse.Button == event.ButtonLeft && g.onPress != nil {
			g.onPress(int(mouse.GlobalPosition.X), int(mouse.GlobalPosition.Y))
		}
		return true
	}
	return false
}
