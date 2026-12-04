package ui

import (
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
	"github.com/kivutar/goro/client"
	"github.com/kivutar/goro/config"
	"github.com/kivutar/goro/input"
	"github.com/kivutar/goro/ui/rotheme"
)

type WindowOption func(*windowConfig)

type windowConfig struct {
	title        string
	titleSignal  state.ReadonlySignal[string]
	closeButton  bool
	titleButtons []windowTitleButton
	content      widget.Widget
	footer       widget.Widget
	onClose      func()
	width        float32
	height       float32
	titleBar     bool
	radius       float32
	background   *widget.Color
	resizeGrip   widget.Widget
}

type windowTitleButton struct {
	kind    rotheme.IconButtonKind
	onClick func()
}

// windowFrame retains the title-bar close action for keyboard closing too.
// This preserves each window's cleanup and server cancellation behavior.
type windowFrame struct {
	*primitives.BoxWidget
	onClose func()
}

const (
	ROWindowTitleHeight   = 28
	ROWindowFooterHeight  = 42
	ROWindowFooterPadding = 10
	ROWindowFooterGap     = 8
	windowScreenMargin    = 8
	windowDirtyPadding    = 2
	windowTitleButtonSize = 17
	windowTitleButtonGap  = 2
	windowTitleButtonPadR = 7
)

func Win(options ...WindowOption) widget.Widget {
	cfg := windowConfig{
		width:    300,
		height:   240,
		titleBar: true,
		radius:   WindowRadius,
	}
	for _, option := range options {
		option(&cfg)
	}

	children := make([]widget.Widget, 0, 3)
	if cfg.titleBar {
		var title widget.Widget = rotheme.Title(cfg.title)
		if cfg.titleSignal != nil {
			title = &windowTitleText{
				TextWidget: rotheme.Title("").ContentSignal(cfg.titleSignal),
				signal:     cfg.titleSignal,
			}
		}
		titleContent := primitives.HBox(
			title,
			primitives.Expanded(primitives.Box()),
			windowTitleButtons(cfg.titleButtons, cfg.closeButton, cfg.onClose),
		).
			CrossAlign(primitives.CrossAxisCenter).
			PaddingLeft(12).
			PaddingRight(7).
			Height(ROWindowTitleHeight)
		children = append(children, roTitleBar(titleContent))
	}
	if cfg.content != nil {
		children = append(children, primitives.Expanded(cfg.content))
	}
	if cfg.footer != nil {
		footerBody := primitives.Box(
			primitives.Expanded(primitives.Box()),
			cfg.footer,
			primitives.Expanded(primitives.Box()),
		).
			CrossAlign(primitives.CrossAxisStretch).
			PaddingXY(ROWindowFooterPadding, 0).
			Height(ROWindowFooterHeight - 1)
		if cfg.resizeGrip != nil {
			// The grip takes the footer's bottom-right corner.
			footerBody = primitives.HBox(
				primitives.Expanded(footerBody),
				cfg.resizeGrip,
			).
				CrossAlign(primitives.CrossAxisStretch).
				Height(ROWindowFooterHeight - 1)
		}
		footer := primitives.Box(
			primitives.HBox(
				primitives.Expanded(
					primitives.Box().
						Height(1).
						Background(rotheme.Default.Colors.FooterLine),
				),
			).
				Height(1),
			&roFooterWidget{BoxWidget: footerBody},
		).
			CrossAlign(primitives.CrossAxisStretch)
		children = append(children,
			footer,
		)
	}

	background := rotheme.Default.Colors.WindowBody
	if cfg.background != nil {
		background = *cfg.background
	}
	box := primitives.Box(children...).
		CrossAlign(primitives.CrossAxisStretch).
		Width(cfg.width).
		Height(cfg.height).
		Background(background).
		BorderStyle(1, rotheme.Default.Colors.WindowBorder).
		Rounded(cfg.radius)
	if cfg.onClose == nil {
		return box
	}
	return &windowFrame{BoxWidget: box, onClose: cfg.onClose}
}

// Unlike a paint-only text binding, a title change also affects header layout.
type windowTitleText struct {
	*primitives.TextWidget
	signal state.ReadonlySignal[string]
}

func (t *windowTitleText) Mount(ctx widget.Context) {
	if scheduler := ctx.Scheduler(); scheduler != nil {
		t.AddBinding(state.BindToSchedulerLayout(t.signal, t, scheduler))
	}
}

func windowBodyColor(opacity float32) widget.Color {
	color := rotheme.Default.Colors.WindowBody
	color.A *= opacity
	return color
}

func Title(title string) WindowOption {
	return func(cfg *windowConfig) {
		cfg.title = title
	}
}

// TitleSignal updates the title without rebuilding the header's controls.
func TitleSignal(title state.ReadonlySignal[string]) WindowOption {
	return func(cfg *windowConfig) {
		cfg.titleSignal = title
	}
}

func CloseButton(enabled bool) WindowOption {
	return func(cfg *windowConfig) {
		cfg.closeButton = enabled
	}
}

func TitleButton(kind rotheme.IconButtonKind, onClick func()) WindowOption {
	return func(cfg *windowConfig) {
		cfg.titleButtons = append(cfg.titleButtons, windowTitleButton{
			kind:    kind,
			onClick: onClick,
		})
	}
}

func OnClose(onClose func()) WindowOption {
	return func(cfg *windowConfig) {
		cfg.onClose = onClose
	}
}

func Content(content widget.Widget) WindowOption {
	return func(cfg *windowConfig) {
		cfg.content = content
	}
}

func Footer(children ...widget.Widget) WindowOption {
	return func(cfg *windowConfig) {
		if len(children) == 0 {
			cfg.footer = primitives.Box()
			return
		}
		cfg.footer = primitives.HBox(children...).
			Gap(ROWindowFooterGap).
			CrossAlign(primitives.CrossAxisCenter)
	}
}

func footerLabel(text string) widget.Widget {
	return primitives.Box(
		rotheme.Text(text),
	).
		Height(rotheme.Default.Typography.TextSize + rotheme.ButtonPaddingY*2).
		PaddingTop(rotheme.ButtonPaddingY)
}

// FooterResizeGrip puts a window's corner resize grip in its footer.
func FooterResizeGrip(grip widget.Widget) WindowOption {
	return func(cfg *windowConfig) {
		cfg.resizeGrip = grip
	}
}

func Size(width, height float32) WindowOption {
	return func(cfg *windowConfig) {
		cfg.width = width
		cfg.height = height
	}
}

func TitleBar(enabled bool) WindowOption {
	return func(cfg *windowConfig) {
		cfg.titleBar = enabled
	}
}

func Radius(radius float32) WindowOption {
	return func(cfg *windowConfig) {
		cfg.radius = radius
	}
}

func Background(color widget.Color) WindowOption {
	return func(cfg *windowConfig) {
		cfg.background = &color
	}
}

func windowTitleButtons(buttons []windowTitleButton, closeButton bool, onClose func()) widget.Widget {
	children := make([]widget.Widget, 0, len(buttons)+1)
	for _, button := range buttons {
		children = append(children, windowTitleIconButton(button.kind, button.onClick))
	}
	if closeButton || len(buttons) == 0 {
		children = append(children, windowCloseButton(closeButton, onClose))
	}
	return primitives.HBox(children...).
		Gap(windowTitleButtonGap).
		CrossAlign(primitives.CrossAxisCenter)
}

func windowCloseButton(enabled bool, onClose func()) widget.Widget {
	if !enabled {
		return primitives.Box().Width(windowTitleButtonSize).Height(ROWindowTitleHeight)
	}
	return windowTitleIconButton(rotheme.IconButtonClose, onClose)
}

func windowTitleIconButton(kind rotheme.IconButtonKind, onClick func()) widget.Widget {
	return primitives.Box(
		primitives.Expanded(primitives.Box()),
		rotheme.IconButton(kind, onClick),
		primitives.Expanded(primitives.Box()),
	).
		Width(windowTitleButtonSize).
		Height(ROWindowTitleHeight)
}

type Window struct {
	open         bool
	x            int
	y            int
	width        int
	height       int
	titleHeight  int
	dragBounds   geometry.Rect
	positioned   bool
	userMoved    bool
	dragging     bool
	dragLayer    bool
	dragDX       int
	dragDY       int
	dragBottom   int
	titleButtons int
	content      widget.Widget
	placed       widget.Widget
	published    widget.Widget
	opacity      float32
	background   *widget.Color
	fullRedraw   bool
	CloseOnEsc   bool
	ctx          client.Context
	resizer      windowResizer
	resizeDrag   windowResizeDrag
}

func (w *Window) EnsureWindow(width, height int) bool {
	if w.width != 0 {
		return false
	}
	position := w.SavedPosition()
	*w = NewWindow(width, height)
	if position.Set {
		w.x, w.y = position.X, position.Y
		w.userMoved, w.positioned = true, true
	}
	return true
}

func (w *Window) Close() {
	w.endResize(w.ctx)
	w.cancelDragLayer(w.ctx)
	releaseWindowFocus(w.ctx, w.content)
	w.setOpacity(1)
	w.open = false
	w.dragging = false
	w.content = nil
	w.placed = nil
	w.Publish(w.ctx)
}

func NewWindow(width, height int) Window {
	return Window{
		width:        width,
		height:       height,
		titleHeight:  ROWindowTitleHeight,
		titleButtons: 1,
		opacity:      1,
		CloseOnEsc:   true,
	}
}

func (w *Window) setTitleButtonCount(count int) {
	w.titleButtons = maxInt(0, count)
}

func (w *Window) Open(ctx client.Context, content widget.Widget) {
	w.ctx = ctx
	w.open = true
	w.ensurePosition(ctx)
	w.keepOnScreen(ctx)
	w.SetContent(content)
}

func (w *Window) OpenAt(x, y int, content widget.Widget) {
	w.open = true
	w.x = x
	w.y = y
	w.positioned = true
	w.SetContent(content)
}

func (w *Window) IsOpen() bool {
	return w.open
}

func (w *Window) SetContent(content widget.Widget) {
	w.cancelDragLayer(w.ctx)
	w.content = content
	if overlay := w.positionedOverlay(); overlay != nil {
		damage := overlay.setChild(content, windowWidgetContext(w.ctx))
		w.setOpacity(1)
		invalidateWindowLayout(w.ctx)
		invalidateWindowRect(w.ctx, damage)
		return
	}
	w.placed = nil
	w.setOpacity(1)
}

func (w *Window) RebindContent(ctx client.Context, content widget.Widget) {
	if w == nil || !w.open {
		return
	}
	w.Unpublish(ctx)
	w.placed = nil
	w.ctx = ctx
	w.SetContent(content)
	w.Publish(ctx)
}

func (w *Window) Publish(ctx client.Context) {
	if w == nil || ctx.UIManager == nil {
		return
	}
	w.ctx = ctx
	if !w.open || w.content == nil {
		w.Unpublish(ctx)
		return
	}
	root := w.Widget()
	if root == nil {
		return
	}
	if root == w.published {
		return
	}
	if w.fullRedraw {
		markNeedsRedraw(root)
	}
	w.Unpublish(ctx)
	w.published = root
	ctx.UIManager.AddOverlay(root)
}

func (w *Window) Raise(ctx client.Context) {
	if w == nil || w.published == nil || ctx.UIManager == nil {
		return
	}
	if manager, ok := ctx.UIManager.(interface{ RaiseOverlay(widget.Widget) }); ok {
		manager.RaiseOverlay(w.published)
	}
}

func (w *Window) Unpublish(ctx client.Context) {
	if w == nil || ctx.UIManager == nil || w.published == nil {
		return
	}
	w.cancelDragLayer(ctx)
	clearPositionedOverlayDamage(w.published)
	ctx.UIManager.RemoveOverlay(w.published)
	w.published = nil
}

func (w *Window) SetSize(width, height int) {
	if w.width == width && w.height == height {
		return
	}
	w.cancelDragLayer(w.ctx)
	w.width = width
	w.height = height
	w.placed = nil
}

func (w *Window) SetBackground(color widget.Color) {
	w.background = &color
	w.setOpacity(w.opacity)
}

func (w *Window) SetFullRedraw(enabled bool) {
	w.fullRedraw = enabled
}

func (w *Window) SetAutoPosition(x, y int) bool {
	if w.userMoved {
		return false
	}
	if w.x == x && w.y == y && w.positioned {
		return false
	}
	w.positioned = true
	w.setPosition(w.ctx, x, y)
	return true
}

func (w *Window) Update(ctx client.Context) bool {
	w.ctx = ctx
	if !w.open || ctx.Input == nil {
		return false
	}
	// The world updates windows in a stable order, not z-order. While another
	// window owns the renderer's drag capture, yielding here prevents an
	// overlapped window from consuming the frame before the owner is updated.
	if !w.dragging && !w.resizeDrag.active && (windowDragActive(ctx) || otherWindowResizing(ctx, w)) {
		return false
	}
	if w.resizeDrag.active {
		w.updateResize(ctx)
		return true
	}
	w.ensurePosition(ctx)
	screenW, screenH := ctx.ScreenSize()
	if w.dragging {
		if ctx.Input.MousePressed(input.MouseButtonLeft) {
			x := clampWindowInt(ctx.Input.MouseX-w.dragDX, windowScreenMargin, maxInt(windowScreenMargin, screenW-w.width-windowScreenMargin))
			dragHeight := w.height + maxInt(0, w.dragBottom)
			y := clampWindowInt(ctx.Input.MouseY-w.dragDY, windowScreenMargin, maxInt(windowScreenMargin, screenH-dragHeight-windowScreenMargin))
			w.setDragPosition(ctx, x, y)
			return true
		}
		w.dragging = false
		w.endDragLayer(ctx)
		return true
	}
	if ctx.Input.JustPressed(input.KeyEscape) {
		if !w.CloseOnEsc || !w.escapePressed(ctx) {
			return false
		}
		if frame, ok := w.content.(*windowFrame); ok && frame.onClose != nil {
			frame.onClose()
		} else {
			w.Close()
		}
		return true
	}
	inside := w.pointInside(ctx, ctx.Input.MouseX, ctx.Input.MouseY)
	if !ctx.Input.MouseJustPressed(input.MouseButtonLeft) {
		return inside
	}
	if !inside {
		return false
	}
	w.Raise(ctx)
	dragBounds := w.dragBounds
	if dragBounds.IsEmpty() {
		dragBounds = geometry.NewRect(0, 0, float32(w.width), float32(w.titleHeight))
	}
	if pointInRect(ctx.Input.MouseX-w.x, ctx.Input.MouseY-w.y,
		int(dragBounds.Min.X), int(dragBounds.Min.Y), int(dragBounds.Width()), int(dragBounds.Height())) {
		if w.titleButtonHit(ctx.Input.MouseX, ctx.Input.MouseY) {
			return true
		}
		w.dragging = true
		w.userMoved = true
		w.dragDX = ctx.Input.MouseX - w.x
		w.dragDY = ctx.Input.MouseY - w.y
		w.beginDragLayer(ctx)
		return true
	}
	return true
}

func (w *Window) pointInside(ctx client.Context, x, y int) bool {
	if manager, ok := ctx.UIManager.(interface{ OverlayAt(int, int) widget.Widget }); ok && w.published != nil {
		return manager.OverlayAt(x, y) == w.published
	}
	return pointInRect(x, y, w.x, w.y, w.width, w.height)
}

func (w *Window) ensurePosition(ctx client.Context) {
	if w.positioned {
		return
	}
	screenW, screenH := ctx.ScreenSize()
	w.placeNew(ctx, (screenW-w.width)/2, (screenH-w.height)/2)
}

// placeNew keeps a new window on screen and offsets coincident title bars so
// opening another instance leaves the previous instance accessible.
func (w *Window) placeNew(ctx client.Context, x, y int) {
	screenW, screenH := ctx.ScreenSize()
	maxX := maxInt(windowScreenMargin, screenW-w.width-windowScreenMargin)
	maxY := maxInt(windowScreenMargin, screenH-w.height-windowScreenMargin)
	x = clampWindowInt(x, windowScreenMargin, maxX)
	y = clampWindowInt(y, windowScreenMargin, maxY)
	if manager, ok := ctx.UIManager.(*Manager); ok {
		for attempts := 0; attempts < len(manager.overlays); attempts++ {
			occupied := false
			for _, root := range manager.overlays {
				other, ok := root.(*positionedOverlay)
				if ok && root != w.placed && other.raiseOnPress && other.x == x && other.y == y {
					occupied = true
					break
				}
			}
			if !occupied {
				break
			}
			x += ROWindowTitleHeight
			y += ROWindowTitleHeight
			if x > maxX {
				x = windowScreenMargin
			}
			if y > maxY {
				y = windowScreenMargin
			}
		}
	}
	w.positioned = true
	w.setPosition(ctx, x, y)
}

func (w *Window) setOpacity(opacity float32) {
	changed := w.opacity != opacity
	w.opacity = opacity
	if w.titleHeight <= 0 && w.dragBounds.IsEmpty() {
		return
	}
	box, _ := w.content.(*primitives.BoxWidget)
	if frame, ok := w.content.(*windowFrame); ok {
		box = frame.BoxWidget
	}
	if box != nil {
		background := windowBodyColor(opacity)
		if w.background != nil {
			background = *w.background
			background.A *= opacity
		}
		box.Background(background)
		box.SetNeedsRedraw(true)
	}
	if changed {
		if overlay := w.positionedOverlay(); overlay != nil {
			damage := overlay.markFrameDirty()
			invalidateWindowRect(w.ctx, damage)
		} else if w.placed != nil {
			markNeedsRedraw(w.placed)
			invalidateWindowRect(w.ctx, windowFrameRect(w.x, w.y, w.width, w.height))
		}
	}
}

func (w *Window) Widget() widget.Widget {
	if w == nil || !w.open || w.content == nil {
		return nil
	}
	if w.placed == nil {
		w.placed = positionedWidget(w.content, w.x, w.y, w.width, w.height)
		if overlay := w.positionedOverlay(); overlay != nil {
			overlay.raiseOnPress = true
		}
	} else if overlay, ok := w.placed.(*positionedOverlay); ok {
		overlay.setFrame(w.x, w.y, w.width, w.height)
	}
	w.positionedOverlay().closeOnEsc = w.CloseOnEsc
	return w.placed
}

func topEscapeOverlay(ctx client.Context) widget.Widget {
	if manager, ok := ctx.UIManager.(interface{ TopEscapeOverlay() widget.Widget }); ok {
		return manager.TopEscapeOverlay()
	}
	return nil
}

func (w *Window) escapePressed(ctx client.Context) bool {
	if ctx.Input == nil || !ctx.Input.JustPressed(input.KeyEscape) {
		return false
	}
	top := topEscapeOverlay(ctx)
	return top == nil || top == w.published
}

func releaseWindowFocus(ctx client.Context, root widget.Widget) {
	if root == nil {
		return
	}
	if focus, ok := root.(interface{ SetFocused(bool) }); ok {
		if wc := windowWidgetContext(ctx); wc != nil {
			wc.ReleaseFocus(root)
		}
		focus.SetFocused(false)
	}
	for _, child := range root.Children() {
		releaseWindowFocus(ctx, child)
	}
}

func (w *Window) setPosition(ctx client.Context, x, y int) {
	if w.x == x && w.y == y {
		return
	}
	oldX, oldY := w.x, w.y
	w.x, w.y = x, y
	if overlay := w.positionedOverlay(); overlay != nil {
		damage := overlay.setFrame(x, y, w.width, w.height)
		invalidateWindowRect(ctx, damage)
		return
	}
	w.placed = nil
	damage := windowFrameRect(oldX, oldY, w.width, w.height).Union(windowFrameRect(x, y, w.width, w.height)).Expand(windowDirtyPadding)
	invalidateWindowRect(ctx, damage)
}

func (w *Window) keepOnScreen(ctx client.Context) {
	screenW, screenH := ctx.ScreenSize()
	x := clampWindowInt(w.x, windowScreenMargin, maxInt(windowScreenMargin, screenW-w.width-windowScreenMargin))
	y := clampWindowInt(w.y, windowScreenMargin, maxInt(windowScreenMargin, screenH-w.height-windowScreenMargin))
	w.setPosition(ctx, x, y)
}

// Dragging reports a title-bar move or corner resize in progress, so saved
// settings wait for its end.
func (w *Window) Dragging() bool { return w.dragging || w.resizeDrag.active }

func (w *Window) SavedPosition() config.WindowPosition {
	if !w.userMoved {
		return config.WindowPosition{}
	}
	return config.WindowPosition{X: w.x, Y: w.y, Set: true}
}

// RestorePosition also works before a closed window has been initialized.
// Open clamps the saved coordinates once the window's dimensions are known.
func (w *Window) RestorePosition(ctx client.Context, position config.WindowPosition) {
	if !position.Set {
		return
	}
	w.userMoved, w.positioned = true, true
	w.setPosition(ctx, position.X, position.Y)
	if w.IsOpen() {
		w.keepOnScreen(ctx)
	}
	w.Publish(ctx)
}

func (w *Window) setDragPosition(ctx client.Context, x, y int) {
	if !w.dragLayer {
		w.setPosition(ctx, x, y)
		return
	}
	if w.x == x && w.y == y {
		return
	}
	overlay := w.positionedOverlay()
	if overlay == nil {
		w.dragLayer = false
		w.setPosition(ctx, x, y)
		return
	}
	w.x, w.y = x, y
	overlay.setFrameQuiet(x, y, w.width, w.height)
	if app, ok := ctx.UIApp.(windowDragLayerUIApp); ok {
		app.MoveWindowDragLayer(overlay, w.dragLayerRect())
	}
}

func (w *Window) dragLayerRect() geometry.Rect {
	return windowFrameRect(w.x, w.y, w.width, w.height+maxInt(0, w.dragBottom))
}

func (w *Window) positionedOverlay() *positionedOverlay {
	overlay, _ := w.placed.(*positionedOverlay)
	return overlay
}

func (w *Window) titleButtonHit(x, y int) bool {
	if w.titleHeight <= 0 || w.width <= 0 || w.titleButtons == 0 {
		return false
	}
	controlsWidth := w.titleButtons*windowTitleButtonSize + (w.titleButtons-1)*windowTitleButtonGap
	left := w.x + w.width - windowTitleButtonPadR - controlsWidth
	top := w.y + (w.titleHeight-windowTitleButtonSize)/2
	return pointInRect(x, y, left, top, controlsWidth, windowTitleButtonSize)
}

func (w *Window) beginDragLayer(ctx client.Context) {
	if w.dragLayer {
		return
	}
	overlay := w.positionedOverlay()
	if overlay == nil {
		if root := w.Widget(); root != nil {
			overlay, _ = root.(*positionedOverlay)
		}
	}
	if overlay == nil {
		return
	}
	app, ok := ctx.UIApp.(windowDragLayerUIApp)
	if !ok || !app.BeginWindowDragLayer(overlay, w.dragLayerRect()) {
		return
	}
	w.dragLayer = true
	overlay.hidden = true
	damage := overlay.markFrameDirty()
	invalidateWindowRect(ctx, damage)
}

func (w *Window) endDragLayer(ctx client.Context) {
	w.finishDragLayer(ctx, false)
}

func (w *Window) cancelDragLayer(ctx client.Context) {
	w.finishDragLayer(ctx, true)
}

func (w *Window) finishDragLayer(ctx client.Context, cancel bool) {
	if !w.dragLayer {
		return
	}
	overlay := w.positionedOverlay()
	if overlay == nil {
		w.dragLayer = false
		return
	}
	if app, ok := ctx.UIApp.(windowDragLayerUIApp); ok {
		if cancel {
			app.CancelWindowDragLayer(overlay)
		} else {
			app.EndWindowDragLayer(overlay)
		}
	}
	w.dragLayer = false
	overlay.hidden = false
	damage := overlay.markFrameDirty()
	invalidateWindowRect(ctx, damage)
}

type rectInvalidatingUIApp interface {
	InvalidateRect(geometry.Rect)
}

type layoutInvalidatingUIApp interface {
	InvalidateLayout()
}

type widgetContextUIApp interface {
	WidgetContext() widget.Context
}

type windowDragLayerUIApp interface {
	BeginWindowDragLayer(token any, rect geometry.Rect) bool
	MoveWindowDragLayer(token any, rect geometry.Rect)
	EndWindowDragLayer(token any)
	CancelWindowDragLayer(token any)
}

type windowDragStateUIApp interface {
	WindowDragActive() bool
}

func windowDragActive(ctx client.Context) bool {
	app, ok := ctx.UIApp.(windowDragStateUIApp)
	return ok && app.WindowDragActive()
}

func invalidateWindowRect(ctx client.Context, rect geometry.Rect) {
	if ctx.UIApp == nil || rect.IsEmpty() {
		return
	}
	if app, ok := ctx.UIApp.(rectInvalidatingUIApp); ok {
		app.InvalidateRect(rect)
		return
	}
	ctx.UIApp.Invalidate()
}

func invalidateWindowLayout(ctx client.Context) {
	if ctx.UIApp == nil {
		return
	}
	if app, ok := ctx.UIApp.(layoutInvalidatingUIApp); ok {
		app.InvalidateLayout()
		return
	}
	ctx.UIApp.Invalidate()
}

func windowWidgetContext(ctx client.Context) widget.Context {
	if app, ok := ctx.UIApp.(widgetContextUIApp); ok {
		return app.WidgetContext()
	}
	return nil
}

func windowFrameRect(x, y, width, height int) geometry.Rect {
	return geometry.NewRect(float32(x), float32(y), float32(width), float32(height))
}

func markNeedsRedraw(root widget.Widget) {
	type redrawSetter interface {
		SetNeedsRedraw(bool)
	}
	if redraw, ok := root.(redrawSetter); ok {
		redraw.SetNeedsRedraw(true)
	}
}

func positionedWidget(content widget.Widget, x, y, width, height int) widget.Widget {
	w := &positionedOverlay{
		child:  content,
		x:      x,
		y:      y,
		width:  width,
		height: height,
	}
	w.SetVisible(true)
	w.SetEnabled(true)
	w.SetBounds(windowFrameRect(x, y, width, height))
	if setter, ok := content.(interface{ SetParent(widget.Widget) }); ok {
		setter.SetParent(w)
	}
	return w
}

func clearPositionedOverlayDamage(root widget.Widget) {
	overlay, ok := root.(*positionedOverlay)
	if !ok {
		return
	}
	overlay.clearDamage()
	overlay.hidden = false
}

type positionedOverlay struct {
	widget.WidgetBase
	child         widget.Widget
	x, y          int
	width, height int
	damage        geometry.Rect
	hasDamage     bool
	hidden        bool
	raiseOnPress  bool
	closeOnEsc    bool
}

func (w *positionedOverlay) setFrame(x, y, width, height int) geometry.Rect {
	if w.x == x && w.y == y && w.width == width && w.height == height {
		return geometry.Rect{}
	}
	oldFrame := w.frameRect()
	w.x, w.y = x, y
	w.width, w.height = width, height
	newFrame := w.frameRect()
	w.SetBounds(newFrame)
	w.SetScreenOrigin(newFrame.Min)
	return w.markDamage(oldFrame.Union(newFrame))
}

func (w *positionedOverlay) setFrameQuiet(x, y, width, height int) {
	w.x, w.y = x, y
	w.width, w.height = width, height
	frame := w.frameRect()
	w.SetBounds(frame)
	w.SetScreenOrigin(frame.Min)
}

func (w *positionedOverlay) setChild(child widget.Widget, ctx widget.Context) geometry.Rect {
	if w.child == child {
		return w.markFrameDirty()
	}
	if w.child != nil {
		widget.UnmountTree(w.child)
	}
	w.child = child
	if child != nil {
		if setter, ok := child.(interface{ SetParent(widget.Widget) }); ok {
			setter.SetParent(w)
		}
		if ctx != nil {
			widget.MountTree(child, ctx)
		}
	}
	return w.markFrameDirty()
}

func (w *positionedOverlay) markFrameDirty() geometry.Rect {
	return w.markDamage(w.frameRect())
}

func (w *positionedOverlay) markDamage(rect geometry.Rect) geometry.Rect {
	if rect.IsEmpty() {
		return geometry.Rect{}
	}
	rect = rect.Expand(windowDirtyPadding)
	if w.hasDamage && !w.damage.IsEmpty() {
		w.damage = w.damage.Union(rect)
	} else {
		w.damage = rect
	}
	w.hasDamage = true
	w.MarkRedrawLocal()
	return rect
}

func (w *positionedOverlay) frameRect() geometry.Rect {
	return windowFrameRect(w.x, w.y, w.width, w.height)
}

func (w *positionedOverlay) ScreenBounds() geometry.Rect {
	if w.hasDamage && !w.damage.IsEmpty() {
		return w.damage
	}
	return w.WidgetBase.ScreenBounds()
}

func (w *positionedOverlay) clearDamage() {
	w.damage = geometry.Rect{}
	w.hasDamage = false
}

func (w *positionedOverlay) Layout(ctx widget.Context, _ geometry.Constraints) geometry.Size {
	size := geometry.Sz(float32(w.width), float32(w.height))
	w.SetBounds(geometry.NewRect(float32(w.x), float32(w.y), size.Width, size.Height))
	if w.child != nil {
		w.child.Layout(ctx, geometry.Tight(size))
		if setter, ok := w.child.(interface{ SetBounds(geometry.Rect) }); ok {
			setter.SetBounds(geometry.FromPointSize(geometry.Point{}, size))
		}
	}
	return size
}

func (w *positionedOverlay) Draw(ctx widget.Context, canvas widget.Canvas) {
	defer w.clearDamage()
	if !w.IsVisible() || w.hidden || w.child == nil {
		return
	}
	canvas.PushTransform(w.Bounds().Min)
	widget.StampScreenOrigin(w.child, canvas)
	if w.hasDamage {
		widget.ClearRedrawInTree(w.child)
	}
	widget.DrawChild(w.child, ctx, canvas)
	canvas.PopTransform()
}

func (w *positionedOverlay) Event(ctx widget.Context, e event.Event) bool {
	if !w.IsVisible() || !w.IsEnabled() || w.hidden || w.child == nil {
		return false
	}
	switch ev := e.(type) {
	case *event.MouseEvent:
		if !w.Bounds().Contains(ev.Position) {
			return false
		}
		local := *ev
		local.Position = ev.Position.Sub(w.Bounds().Min)
		w.child.Event(ctx, &local)
		return true
	case *event.WheelEvent:
		if !w.Bounds().Contains(ev.Position) {
			return false
		}
		local := *ev
		local.Position = ev.Position.Sub(w.Bounds().Min)
		w.child.Event(ctx, &local)
		return true
	default:
		return w.child.Event(ctx, e)
	}
}

func (w *positionedOverlay) Children() []widget.Widget {
	if w.hidden || w.hasDamage || w.child == nil {
		return nil
	}
	return []widget.Widget{w.child}
}

func centeredWindowRect(ctx client.Context, width, height int) (int, int, int, int) {
	screenW, screenH := ctx.ScreenSize()
	x := (screenW - width) / 2
	y := (screenH - height) / 2
	if x < windowScreenMargin {
		x = windowScreenMargin
	}
	if y < windowScreenMargin {
		y = windowScreenMargin
	}
	return x, y, width, height
}

func clampWindowInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}
