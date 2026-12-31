package repository

import (
	"strings"

	"github.com/go-git/go-git/v5/plumbing/object"
)

// CommitData describes one revision of the file.
type CommitData struct {
	author     string
	committer  string
	FullCommit string
	Hash       string
	message    string
	shortHash  string
}

func newCommitData(c *object.Commit) (d CommitData) {
	d.author = c.Author.String()
	d.committer = c.Committer.String()
	d.FullCommit = c.String()
	d.Hash = c.Hash.String()
	d.message = c.Message
	d.shortHash = c.Hash.String()[:8]

	return d
}

func (c CommitData) Label() string {
	subject, _, _ := strings.Cut(c.message, "\n")
	return c.shortHash + " - " + strings.TrimSuffix(subject, "\r")
}
