package main

import (
	"context"
	"fmt"
	"os"
	"path"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/skeletonkey/git-file-history-explorer/pkg/report"
	"github.com/skeletonkey/git-file-history-explorer/pkg/repository"
)

// Notes:
// goland ~/.gvm/pkgsets/go1.20/global/pkg/mod/fyne.io/fyne/v2\@v2.3.5/
//    cmd/fyne_demo/tutorials
// fyne_demo &

const (
	version = "0.2.2"

	firstCommitIndex widget.ListItemID = 0

	// window sizes
	windowHeight float32 = 700
	windowWidth  float32 = 1200

	// splits
	commitListToDetails float64 = .8
	commitInfoToFile    float64 = .35
)

type historyList struct {
	widget.List
	selected widget.ListItemID
}

func newHistoryList(canvas fyne.Canvas, length func() int, update func(widget.ListItemID, fyne.CanvasObject)) *historyList {
	list := &historyList{}
	list.ExtendBaseWidget(list)
	list.Length = length
	list.CreateItem = func() fyne.CanvasObject {
		label := widget.NewLabel("template")
		label.Truncation = fyne.TextTruncateEllipsis
		return label
	}
	list.UpdateItem = update
	// Fyne sends keys to the canvas only when no widget has focus.
	canvas.SetOnTypedKey(func(event *fyne.KeyEvent) {
		if canvas.Overlays().Top() == nil && (event.Name == fyne.KeyUp || event.Name == fyne.KeyDown) {
			list.TypedKey(event)
		}
	})
	return list
}

func (list *historyList) onCommitSelected(load func(widget.ListItemID)) {
	list.OnSelected = func(id widget.ListItemID) {
		list.selected = id
		load(id)
	}
}

func (list *historyList) TypedKey(event *fyne.KeyEvent) {
	// Let Fyne move the focus indicator, then select relative to the
	// current commit, including after a failed load restores a selection.
	list.List.TypedKey(event)
	switch event.Name {
	case fyne.KeyUp:
		list.Select(list.selected - 1)
	case fyne.KeyDown:
		list.Select(list.selected + 1)
	}
}

func (list *historyList) appendHistory(commits *[]repository.CommitData, batch []repository.CommitData) {
	first := len(*commits) == 0
	*commits = append(*commits, batch...)
	list.Refresh()
	if first {
		list.Select(firstCommitIndex)
	}
}

func main() {
	filename := getFileName()

	a := app.New()
	w := a.NewWindow(filename)

	var lastCommitId widget.ListItemID = firstCommitIndex

	repo, err := repository.OpenRepo(filename)
	report.PanicOnError(err)

	fileContentsLabel := widget.NewLabel("")
	commitDetailsLabel := widget.NewLabel("Loading history…")

	commitList := newHistoryList(w.Canvas(),
		func() int {
			return len(repo.Commits)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(repo.Commits[i].Label())
		})
	commitList.onCommitSelected(func(id widget.ListItemID) {
		fileContents, err := repo.GetFileLogs(id)
		if err != nil {
			report.ErrorPopUp(
				fmt.Errorf("unable to get logs for commit %s: %s", repo.Commits[id].Hash, err),
				w,
				func() { commitList.Select(lastCommitId) },
			)

			return
		}
		fileContentsLabel.SetText(fileContents)
		commitDetailsLabel.SetText(repo.Commits[id].FullCommit)
	})
	commitList.OnUnselected = func(id widget.ListItemID) {
		lastCommitId = id
	}

	leftSplit := container.NewVSplit(commitList, container.NewScroll(commitDetailsLabel))
	leftSplit.Offset = commitListToDetails

	screenSplit := container.NewHSplit(leftSplit, container.NewScroll(fileContentsLabel))
	screenSplit.Offset = commitInfoToFile
	w.SetContent(container.NewGridWithColumns(1, screenSplit))

	w.Resize(fyne.NewSize(windowWidth, windowHeight))
	w.CenterOnScreen()
	title := fmt.Sprintf("%s [ver. %s]", repo.GetTitle(), version)
	w.SetTitle(title + " — Loading history…")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.SetOnClosed(cancel)
	a.Lifecycle().SetOnStarted(func() {
		go func() {
			err := repo.WalkHistory(ctx, func(batch []repository.CommitData) {
				fyne.Do(func() {
					if ctx.Err() == nil {
						commitList.appendHistory(&repo.Commits, batch)
					}
				})
			})
			fyne.Do(func() {
				if ctx.Err() != nil {
					return
				}
				w.SetTitle(title)
				if err != nil {
					if len(repo.Commits) == 0 {
						commitDetailsLabel.SetText("Could not load history.")
					}
					report.ErrorPopUp(err, w, nil)
				} else if len(repo.Commits) == 0 {
					commitDetailsLabel.SetText("No history for this file.")
				}
			})
		}()
	})
	w.ShowAndRun()
}

// getFileName checks that a filename is provided and that the file exists
func getFileName() string {
	if len(os.Args) == 1 {
		_, filename := path.Split(os.Args[0])
		report.PanicOnError(fmt.Errorf("%s requires a filename as an argument", filename))
	}
	fileInfo, err := os.Stat(os.Args[1])
	if err != nil {
		report.PanicOnError(fmt.Errorf("error attempting to get FileInfo for %s: %s", os.Args[1], err))
	}
	if fileInfo.IsDir() {
		report.PanicOnError(fmt.Errorf("filename (%s) provided is a directory", fileInfo.Name()))
	}

	return os.Args[1]
}
