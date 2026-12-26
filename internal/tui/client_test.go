package tui

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/tmasterson/go-chirp/internal/radio"
)

func testModel() *Model {
	return NewModel("CHIRP", []radio.Memory{
		{Number: 1, Name: "ONE", FrequencyHz: 146000000, Mode: radio.ModeFM},
		{Number: 2, Name: "TWO", FrequencyHz: 147000000, Mode: radio.ModeFM},
	})
}

func TestModelKeyboardNavigation(t *testing.T) {
	model := testModel()
	if model.HandleKey(tcell.NewEventKey(tcell.KeyDown, 0, 0)) != ActionMoveDown ||
		model.Selected != 1 {
		t.Fatalf("selected = %d", model.Selected)
	}
	if model.HandleKey(tcell.NewEventKey(tcell.KeyDown, 0, 0)) != ActionMoveDown ||
		model.Selected != 1 {
		t.Fatalf("selection exceeded bounds: %d", model.Selected)
	}
	if model.HandleKey(tcell.NewEventKey(tcell.KeyRune, 'k', 0)) != ActionMoveUp ||
		model.Selected != 0 {
		t.Fatalf("selected = %d", model.Selected)
	}
}

func TestSimulationScreenResizeInputAndNoColor(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	go func() {
		time.Sleep(10 * time.Millisecond)
		screen.SetSize(40, 8)
		screen.PostEvent(tcell.NewEventResize(40, 8))
		screen.PostEvent(tcell.NewEventKey(tcell.KeyDown, 0, 0))
		screen.PostEvent(tcell.NewEventKey(tcell.KeyRune, 'q', 0))
	}()
	client := &Client{Screen: screen, Model: testModel(), NoColor: true}
	if err := client.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestSelectedRowOwnsHighlightAndCursor(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()

	model := testModel()
	model.Selected = 1
	client := &Client{Screen: screen, Model: model, NoColor: true}
	client.draw()

	cursorX, cursorY, visible := screen.GetCursor()
	if cursorX != 0 || cursorY != 3 || !visible {
		t.Fatalf("cursor = (%d, %d, %t), want (0, 3, true)", cursorX, cursorY, visible)
	}
	cells, width, _ := screen.GetContents()
	selectedStyle := cells[3*width].Style
	unselectedStyle := cells[2*width].Style
	if selectedStyle == unselectedStyle {
		t.Fatal("selected row does not have a distinct style")
	}
}

func TestCancellationLeavesRun(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := (&Client{Screen: screen, Model: testModel()}).Run(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("run error = %v", err)
	}
}

func TestRenderPlainHandlesSmallScreens(t *testing.T) {
	if lines := RenderPlain(testModel(), 0, 0); lines != nil {
		t.Fatalf("lines = %#v", lines)
	}
}
