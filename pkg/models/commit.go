package models

import (
	"fmt"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// CommitStat represents the statistics for a commit
// It contains information about the author, commit hash, committer, message, insertions, deletions, and files changed
// The FileStats field is inherited from go-git object.FileStats: {}
type CommitStat struct {
	Author           string        // Author's name
	Hash             plumbing.Hash // Commit hash
	When             time.Time     // Commit timestamp
	Committer        string        // Committer's name
	Message          string        // Commit message
	Insertions       int           // Total number of insertions
	Deletions        int           // Total number of deletions
	object.FileStats               // File statistics from go-git.  Includes insertions and deletions on a per-file basis
}

// newCommitStat creates a new CommitStat object from a go-git.Commit object
// It also calculates the total number of insertions and deletions from the commit.FileStats field
// Returns an error if the commit.FileStats field is not available
func NewCommitStat(commit *object.Commit) (*CommitStat, error) {

	commitStat := &CommitStat{
		Author:     commit.Author.Name,
		When:       commit.Committer.When,
		Hash:       commit.Hash,
		Committer:  commit.Committer.Name,
		Message:    commit.Message,
		Insertions: 0,
		Deletions:  0,
	}

	// Calculate total insertions and deletions from the commit.FileStats field
	stats, err := commit.Stats()
	if err != nil {
		return nil, err
	}

	for _, fileStat := range stats {
		commitStat.Insertions += int(fileStat.Addition)
		commitStat.Deletions += int(fileStat.Deletion)
	}

	commitStat.FileStats = stats

	return commitStat, nil
}

/**
* Common Interfaces
 */

// Less compares two CommitStat objects based on the commit timestamp
func (c *CommitStat) Less(other CommitStat) bool {
	return c.When.Before(other.When)
}

// Equal compares two CommitStat objects based on the Hash and returns true if they are equal
func (c *CommitStat) Equal(other CommitStat) bool {
	return c.Hash == other.Hash
}

// String returns a string representation of the CommitStat object
func (c *CommitStat) String() string {
	return "Author: " + c.Author +
		"\nHash: " + c.Hash.String() +
		"\nCommitter: " + c.Committer +
		"\nWhen: " + c.When.Format(time.RFC3339) +
		"\nMessage: " + c.Message +
		"\nInsertions: " + fmt.Sprint(c.Insertions) +
		"\nDeletions: " + fmt.Sprint(c.Deletions) +
		"\nFiles Changed: " +
		"\n" + c.FileStats.String()
}
