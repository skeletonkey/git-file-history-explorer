package main

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/skeletonkey/git-file-history-explorer/pkg/repository"
)

func TestCommitNavigation(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	w := a.NewWindow("history")
	defer w.Close()
	list := newHistoryList(w.Canvas(), func() int { return 3 }, func(widget.ListItemID, fyne.CanvasObject) {})
	w.SetContent(list)
	var selected []int
	list.onCommitSelected(func(id widget.ListItemID) { selected = append(selected, id) })
	list.Select(0)
	canvas := w.Canvas()
	key := canvas.OnTypedKey()
	if key == nil {
		t.Fatal("no canvas key handler")
	}
	key(&fyne.KeyEvent{Name: fyne.KeyDown})
	if !slices.Equal(selected, []int{0, 1}) {
		t.Errorf("unfocused Down: got %v", selected)
	}
	canvas.Focus(list)
	canvas.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if !slices.Equal(selected, []int{0, 1, 2}) {
		t.Errorf("focused Down: got %v", selected)
	}
	canvas.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	canvas.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	list.Select(0)
	canvas.Unfocus()
	overlay := widget.NewLabel("dialog")
	canvas.Overlays().Add(overlay)
	key(&fyne.KeyEvent{Name: fyne.KeyDown})
	canvas.Overlays().Remove(overlay)
	key(&fyne.KeyEvent{Name: fyne.KeyUp})
	key(&fyne.KeyEvent{Name: fyne.KeyRight})
	key(&fyne.KeyEvent{Name: fyne.KeyDown})
	if !slices.Equal(selected, []int{0, 1, 2, 1, 0, 1}) {
		t.Errorf("selection sequence: got %v", selected)
	}
}

func TestHistoryListTruncatesAtAvailableWidth(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	w := a.NewWindow("history")
	defer w.Close()
	list := newHistoryList(w.Canvas(), func() int { return 1 }, func(widget.ListItemID, fyne.CanvasObject) {})
	label := list.CreateItem().(*widget.Label)
	if label.Wrapping != fyne.TextWrapOff || label.Truncation != fyne.TextTruncateEllipsis {
		t.Fatal("expected a single line with an ellipsis on overflow")
	}
}

func TestSelectionWhileLoadingHistory(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	w := a.NewWindow("history")
	defer w.Close()
	var commits []repository.CommitData
	list := newHistoryList(w.Canvas(), func() int { return len(commits) }, func(widget.ListItemID, fyne.CanvasObject) {})
	w.SetContent(list)
	var selected []int
	list.onCommitSelected(func(id widget.ListItemID) { selected = append(selected, id) })
	list.appendHistory(&commits, []repository.CommitData{{}})
	list.appendHistory(&commits, []repository.CommitData{{}})
	list.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	list.appendHistory(&commits, []repository.CommitData{{}})
	list.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if !slices.Equal(selected, []int{0, 1, 2}) {
		t.Fatalf("selection changed during loading: %v", selected)
	}
}
