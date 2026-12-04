package ui

import (
	"testing"

	"github.com/kivutar/goro/client"
	"github.com/kivutar/goro/input"
)

func TestWhisperWindowOpensForTarget(t *testing.T) {
	var window WhisperWindow

	window.Open(client.Context{}, "Alice Smith")

	if !window.IsOpen() {
		t.Fatal("whisper window did not open")
	}
	if window.target != "Alice Smith" {
		t.Fatalf("target = %q, want Alice Smith", window.target)
	}
}

func TestWhisperWindowSubmitKeepsTargetWithSpaces(t *testing.T) {
	var window WhisperWindow
	window.Open(client.Context{}, "Alice Smith")
	window.input = "hello"

	window.submit(client.Context{})

	action := window.PopAction()
	if action.Target != "Alice Smith" || action.Message != "hello" {
		t.Fatalf("action = %+v, want target Alice Smith and message hello", action)
	}
}

func TestWhisperWindowFocusedEnterSubmitsImmediately(t *testing.T) {
	inputState := input.NewState()
	var window WhisperWindow
	ctx := client.Context{Input: inputState}
	window.Open(ctx, "Alice Smith")
	window.input = "hello"
	window.inputWidget(ctx).SetFocused(true)
	inputState.SetKey(input.KeyEnter, true)

	if !window.Update(ctx) {
		t.Fatal("focused enter did not consume the whisper window update")
	}
	action := window.PopAction()
	if action.Target != "Alice Smith" || action.Message != "hello" {
		t.Fatalf("action = %+v, want target Alice Smith and message hello", action)
	}
}

func TestWhisperWindowRebindRecreatesInputField(t *testing.T) {
	var window WhisperWindow
	ctx := client.Context{}
	window.Open(ctx, "Alice Smith")
	oldInput := window.inputField
	if oldInput == nil {
		t.Fatal("whisper window did not create input field")
	}

	window.Rebind(ctx)

	if window.inputField == nil {
		t.Fatal("whisper window did not recreate input field")
	}
	if window.inputField == oldInput {
		t.Fatal("whisper window rebind reused stale input field")
	}
}

func TestWhisperWindowCornerResizeSnapsToClassicLimits(t *testing.T) {
	ctx := Context{Input: input.NewState(), UIManager: NewManager(), ScreenW: 1024, ScreenH: 768}
	var window WhisperWindow
	window.Open(ctx, "Alice")
	window.OpenAt(100, 100, window.content)
	window.Publish(ctx)
	startW, startH := window.width, window.height
	if startW != whisperWindowW || startH != ROWindowTitleHeight+whisperWindowContentH+ROWindowFooterHeight {
		t.Fatalf("default size = %dx%d", startW, startH)
	}

	ctx.Input.SetMousePosition(100+startW-4, 100+startH-4)
	ctx.Input.SetMouseButton(input.MouseButtonLeft, true)
	window.beginResize(ctx, 100+startW-4, 100+startH-4)
	ctx.Input.EndFrame()

	// UIWhisperWnd grows from 280x120 to at most 504x376: 7 extra columns
	// and 8 extra rows of 32 pixels.
	for _, step := range []struct {
		dx, dy int
		want   windowGrid
	}{
		{dx: 31, dy: 31, want: windowGrid{cols: 1, rows: 1}},
		{dx: 64, dy: 96, want: windowGrid{cols: 3, rows: 4}},
		{dx: 600, dy: 600, want: windowGrid{cols: 8, rows: 9}},
		{dx: -600, dy: -600, want: windowGrid{cols: 1, rows: 1}},
	} {
		ctx.Input.SetMousePosition(100+startW-4+step.dx, 100+startH-4+step.dy)
		if !window.Update(ctx) {
			t.Fatalf("resize drag step %+v was not consumed", step)
		}
		ctx.Input.EndFrame()
		if got := window.gridSize(); got != step.want {
			t.Fatalf("after %+v grid = %+v, want %+v", step, got, step.want)
		}
		wantW := startW + (step.want.cols-1)*32
		wantH := startH + (step.want.rows-1)*32
		if window.width != wantW || window.height != wantH {
			t.Fatalf("after %+v size = %dx%d, want %dx%d", step, window.width, window.height, wantW, wantH)
		}
	}
}
