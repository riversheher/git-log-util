package main

import (
	"fmt"
	"time"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/riversheher/git-log-util/pkg/models"
)

func main() {

	// open a local repository at the given path
	repo, err := git.PlainOpen("/home/chive/Projects/MitigationPlanner")
	if err != nil {
		fmt.Println("Error opening repository:", err)
		return
	}

	since := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	until := time.Now()
	options := &git.LogOptions{
		Since: &since,
		Until: &until,
	}

	commitIterator, err := repo.Log(options)
	if err != nil {
		fmt.Println("Error getting commit iterator:", err)
		return
	}
	defer commitIterator.Close()

	err = commitIterator.ForEach(func(commit *object.Commit) error {

		commitStat, err := models.NewCommitStat(commit)
		if err != nil {
			fmt.Println("Error creating commit stat:", err)
			return err
		}

		fmt.Println(commitStat)
		return nil
	})
}
