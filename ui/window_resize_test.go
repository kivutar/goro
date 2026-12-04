package ui

import (
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
	"github.com/kivutar/goro/config"
	"github.com/kivutar/goro/input"
	"github.com/kivutar/goro/session"
)

func TestInventoryBagCornerResizeSnapsToClassicLimits(t *testing.T) {
	ctx := Context{Input: input.NewState(), Session: &session.Session{}, UIManager: NewManager(), ScreenW: 1024, ScreenH: 768}
	bag := &InventoryBagWindow{}
	bag.Toggle(ctx)
	bag.OpenAt(100, 100, bag.content)
	bag.Publish(ctx)
	startW, startH := bag.width, bag.height

	// A press on the grip starts the drag; Window.Update follows it.
	ctx.Input.SetMousePosition(100+startW-4, 100+startH-4)
	ctx.Input.SetMouseButton(input.MouseButtonLeft, true)
	bag.beginResize(ctx, 100+startW-4, 100+startH-4)
	ctx.Input.EndFrame()

	for _, step := range []struct {
		dx, dy int
		want   windowGrid
	}{
		{dx: 31, dy: 31, want: windowGrid{cols: 8, rows: 5}},   // less than a cell
		{dx: 40, dy: 40, want: windowGrid{cols: 8, rows: 6}},   // 8 columns is the maximum
		{dx: -31, dy: -31, want: windowGrid{cols: 8, rows: 5}}, // shrinking also needs a whole cell
		{dx: -70, dy: -40, want: windowGrid{cols: 6, rows: 4}},
		{dx: -500, dy: -500, want: windowGrid{cols: 6, rows: 4}}, // 4 rows fit the tabs
	} {
		ctx.Input.SetMousePosition(100+startW-4+step.dx, 100+startH-4+step.dy)
		if !bag.Update(ctx, nil, nil, nil, nil, nil, nil) {
			t.Fatalf("resize drag step %+v was not consumed", step)
		}
		ctx.Input.EndFrame()
		if got := bag.gridSize(); got != step.want {
			t.Fatalf("after %+v grid = %+v, want %+v", step, got, step.want)
		}
		if bag.width != inventoryBagWindowWidth(step.want) || bag.height != inventoryBagWindowHeight(step.want) {
			t.Fatalf("after %+v size = %dx%d, want %dx%d", step, bag.width, bag.height, inventoryBagWindowWidth(step.want), inventoryBagWindowHeight(step.want))
		}
		if !bag.Dragging() {
			t.Fatal("settings would save in the middle of a resize")
		}
	}
	if bag.width != startW-2*inventoryBagCell || bag.height != startH-inventoryBagCell {
		t.Fatalf("6x4 inventory = %dx%d", bag.width, bag.height)
	}

	ctx.Input.SetMouseButton(input.MouseButtonLeft, false)
	bag.Update(ctx, nil, nil, nil, nil, nil, nil)
	if bag.Dragging() {
		t.Fatal("resize continued after the button was released")
	}
	if got, want := bag.SavedSize(), (config.WindowGridSize{Cols: 6, Rows: 4, Set: true}); got != want {
		t.Fatalf("saved size = %+v, want %+v", got, want)
	}
}

func TestResizeDragKeepsOtherWindowsFromTakingInput(t *testing.T) {
	s := &session.Session{}
	s.Cart.MaxAmount = 100
	ctx := Context{Input: input.NewState(), Session: s, UIManager: NewManager(), ScreenW: 1024, ScreenH: 768}
	cart := &CartWindow{}
	cart.ensureWindow()
	cart.Open(ctx, cart.widgetTree(ctx, nil))
	cart.OpenAt(100, 100, cart.content)
	cart.Publish(ctx)
	other := NewWindow(200, 200)
	other.OpenAt(500, 100, primitives.Box())
	other.Publish(ctx)

	ctx.Input.SetMousePosition(100+cart.width-4, 100+cart.height-4)
	ctx.Input.SetMouseButton(input.MouseButtonLeft, true)
	cart.beginResize(ctx, 100+cart.width-4, 100+cart.height-4)
	ctx.Input.EndFrame()
	// The pointer crosses another window while the cart grows.
	ctx.Input.SetMousePosition(550, 150)
	if other.Update(ctx) {
		t.Fatal("another window consumed input belonging to the resize")
	}
	if !cart.Update(ctx, nil, nil, nil) {
		t.Fatal("cart did not follow its resize drag")
	}
	if got := cart.gridSize(); got != (windowGrid{cols: 8, rows: 2}) {
		t.Fatalf("cart grid = %+v, want 8x2 (5 rows is the maximum, 2 the minimum)", got)
	}
}

func TestWindowGridSizeRestoreClampsToClassicLimits(t *testing.T) {
	ctx := Context{ScreenW: 1024, ScreenH: 768}
	var bag InventoryBagWindow
	bag.RestoreSize(ctx, config.WindowGridSize{Cols: 20, Rows: 1, Set: true})
	if got := bag.gridSize(); got != (windowGrid{cols: 8, rows: 4}) {
		t.Fatalf("inventory grid = %+v, want 8x4", got)
	}
	var cart CartWindow
	cart.RestoreSize(ctx, config.WindowGridSize{Cols: 1, Rows: 9, Set: true})
	if got := cart.gridSize(); got != (windowGrid{cols: 6, rows: 5}) {
		t.Fatalf("cart grid = %+v, want 6x5", got)
	}
	cart.RestoreSize(ctx, config.WindowGridSize{})
	if got := cart.gridSize(); got != cartGrid.initial || cart.SavedSize().Set {
		t.Fatalf("unset size gave grid %+v saved %+v", got, cart.SavedSize())
	}
}

func TestStaleResizeOwnerReleasesOtherWindows(t *testing.T) {
	ctx := Context{Input: input.NewState(), Session: &session.Session{}, UIManager: NewManager(), ScreenW: 1024, ScreenH: 768}
	bag := &InventoryBagWindow{}
	bag.Toggle(ctx)
	bag.OpenAt(100, 100, bag.content)
	bag.Publish(ctx)
	other := NewWindow(200, 200)
	other.OpenAt(500, 100, primitives.Box())
	other.Publish(ctx)

	ctx.Input.SetMouseButton(input.MouseButtonLeft, true)
	bag.beginResize(ctx, 100+bag.width-4, 100+bag.height-4)
	// The inventory stops updating mid-drag, then the button is released.
	ctx.Input.EndFrame()
	ctx.Input.SetMouseButton(input.MouseButtonLeft, false)
	ctx.Input.EndFrame()
	ctx.Input.SetMousePosition(550, 150)
	if !other.Update(ctx) {
		t.Fatal("a finished resize kept blocking another window")
	}
}

func TestGridResizerRebindDoesNotAllocate(t *testing.T) {
	cart := &CartWindow{}
	cart.ensureWindow()
	if allocs := testing.AllocsPerRun(100, cart.ensureWindow); allocs != 0 {
		t.Fatalf("ensureWindow allocations = %.0f, want 0 per frame", allocs)
	}
}

func TestInventoryBagMinimumRowsAreTheFewestThatFitTheTabs(t *testing.T) {
	lastTabHeight := func(rows int) float32 {
		var bag InventoryBagWindow
		column := bag.tabColumn(Context{}, windowGrid{cols: inventoryBagCols, rows: rows})
		column.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(inventoryBagTabRail, float32(rows*inventoryBagCell))))
		children := column.Children()
		return children[len(children)-1].(interface{ Bounds() geometry.Rect }).Bounds().Height()
	}
	// The box squashes the last tab first when the rail is too short.
	rows := inventoryBagGrid.minRows
	if got := lastTabHeight(rows); got != inventoryBagTabH {
		t.Fatalf("last tab height = %.0f at %d rows, want %d", got, rows, inventoryBagTabH)
	}
	if got := lastTabHeight(rows - 1); got >= inventoryBagTabH {
		t.Fatalf("tabs also fit at %d rows; the minimum could be lower", rows-1)
	}
}
