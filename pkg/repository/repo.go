package repository

import (
	"context"
	"io"
	"path/filepath"
	"time"

	"github.com/go-git/go-git/v5"

	"github.com/skeletonkey/git-file-history-explorer/pkg/report"
)

type repo struct {
	baseDir      string
	Commits      []CommitData
	relativeFile string
}

// NewRepo opens the repository and loads the entire file history.
func NewRepo(file string) repo {
	r, err := OpenRepo(file)
	report.PanicOnError(err)
	err = r.WalkHistory(context.Background(), func(batch []CommitData) {
		r.Commits = append(r.Commits, batch...)
	})
	report.PanicOnError(err)
	return r
}

// OpenRepo resolves the file without scanning its history.
func OpenRepo(file string) (repo, error) {
	dir, err := executeCmd("git", "-C", filepath.Dir(file), "rev-parse", "--show-toplevel")
	if err != nil {
		return repo{}, err
	}
	fullFilename, err := filepath.Abs(file)
	if err != nil {
		return repo{}, err
	}
	name, err := filepath.Rel(dir, fullFilename)
	if err != nil {
		return repo{}, err
	}
	return repo{baseDir: dir, relativeFile: filepath.ToSlash(name)}, nil
}

// WalkHistory delivers the first match immediately, then transfers ownership
// of each batch to emit. Only the caller updates Commits.
func (r *repo) WalkHistory(ctx context.Context, emit func([]CommitData)) error {
	repository, err := git.PlainOpen(r.baseDir)
	if err != nil {
		return err
	}
	filename := r.relativeFile
	it, err := repository.Log(&git.LogOptions{FileName: &filename})
	if err != nil {
		return err
	}
	defer it.Close()

	// The next match may be thousands of unrelated commits away.
	batch := make([]CommitData, 0, 1)
	lastUpdate := time.Now()
	for ctx.Err() == nil {
		c, err := it.Next()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == io.EOF {
			if len(batch) > 0 {
				emit(batch)
			}
			return nil
		}
		if err != nil {
			return err
		}
		batch = append(batch, newCommitData(c))
		if len(batch) == cap(batch) || time.Since(lastUpdate) >= 50*time.Millisecond {
			emit(batch)
			batch = make([]CommitData, 0, 64)
			lastUpdate = time.Now()
		}
	}
	return ctx.Err()
}

func (r *repo) GetFileLogs(commitID int) (string, error) {
	return executeCmd("git", "-C", r.baseDir, "show", r.Commits[commitID].Hash+":"+r.relativeFile)
}

func (r *repo) GetTitle() string {
	return r.baseDir + ":" + r.relativeFile
}
