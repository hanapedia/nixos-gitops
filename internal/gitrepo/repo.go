package gitrepo

import (
	"errors"
	"fmt"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

// OpenOrClone ensures a shallow single-branch clone exists in workdir.
func OpenOrClone(workdir, url, branch string) (*git.Repository, error) {
	r, err := git.PlainOpen(workdir)
	if err == nil {
		return r, nil
	}
	if !errors.Is(err, git.ErrRepositoryNotExists) {
		return nil, err
	}

	ref := plumbing.NewBranchReferenceName(branch)
	return git.PlainClone(workdir, false, &git.CloneOptions{
		URL:           url,
		ReferenceName: ref,
		SingleBranch:  true,
		Depth:         1,
		Tags:          git.NoTags,
	})
}

// FetchAndCheckout fetches origin/<branch>, checks it out, and returns HEAD.
// changed=true if HEAD moved compared to local before update.
func FetchAndCheckout(r *git.Repository, branch string) (commit string, changed bool, err error) {
	ref := plumbing.NewBranchReferenceName(branch)

	// Record current head if present
	var before plumbing.Hash
	if h, e := r.Head(); e == nil {
		before = h.Hash()
	}

	// Fetch remote
	_ = r.Fetch(&git.FetchOptions{RemoteName: "origin", Force: true, Tags: git.NoTags})

	wt, err := r.Worktree()
	if err != nil {
		return "", false, err
	}

	// Checkout branch to latest origin/<branch>
	if err := wt.Checkout(&git.CheckoutOptions{Branch: ref, Force: true}); err != nil {
		return "", false, fmt.Errorf("checkout: %w", err)
	}
	// Pull (noop if up to date)
	_ = wt.Pull(&git.PullOptions{RemoteName: "origin", ReferenceName: ref, Force: true})

	// HEAD after update
	head, err := r.Head()
	if err != nil {
		return "", false, err
	}
	after := head.Hash()
	return after.String(), before != after, nil
}
