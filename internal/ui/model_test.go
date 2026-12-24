package ui

import (
	"context"
	"testing"

	"github.com/tmasterson/go-chirp/internal/radio"
)

func TestEditorModelSelectionAndFocus(t *testing.T) {
	model := NewEditorModel([]radio.Memory{{Number: 1, Name: "one"}, {Number: 2, Name: "two"}})
	model.Move(1)
	if got := model.Selected(); got != 1 {
		t.Fatalf("selected = %d, want 1", got)
	}
	model.Move(10)
	if got := model.Selected(); got != 1 {
		t.Fatalf("selection escaped bounds: %d", got)
	}
	model.SetFocus(FocusName)
	if got := model.Focus(); got != FocusName {
		t.Fatalf("focus = %d, want name", got)
	}
	if err := model.SetName("updated"); err != nil {
		t.Fatal(err)
	}
	memory, ok := model.SelectedMemory()
	if !ok || memory.Name != "updated" {
		t.Fatalf("selected memory = %#v, %v", memory, ok)
	}
}

func TestWorkflowRequiresService(t *testing.T) {
	var workflow Workflow
	if _, err := workflow.Open(context.Background(), "missing"); err == nil {
		t.Fatal("Open unexpectedly succeeded")
	}
}
