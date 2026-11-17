package gitx

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// This file is the throwaway worktree: a copy of the repository at one
// commit, checked out with a detached HEAD, for something that only needs
// to look at it. The UX steward's audits and `sc demo` serve the default
// branch from one. It is on no branch, so nothing done in it can move one,
// and the default branch itself is never checked out a second time.

// DefaultTip is the commit a look at "the default branch" means.
type DefaultTip struct {
	// Branch is the default branch's name.
	Branch string
	// Ref is what was resolved: "<remote>/<branch>" when the repository has
	// a remote, else the branch itself.
	Ref string
	// SHA is the commit Ref points at.
	SHA string
	// Remote is true when Ref is the remote's tip rather than the local
	// branch's.
	Remote bool
	// Fetched is true when the remote was fetched first, so Ref is current.
	Fetched bool
	// FetchErr is why a fetch that was asked for did not happen; the tip
	// is then whatever the last fetch left. Nil when it happened, when none
	// was asked for and when there is no remote.
	FetchErr error
}

// DefaultBranchTip resolves the default branch to a commit: the remote's
// tip when the repository has a remote, because that is where delivered
// work lands, and the local branch's when it has none. With fetch set the
// remote is fetched first; a fetch that fails does not fail the call, it is
// reported in the result and the tip is the last one known.
func (r *Repo) DefaultBranchTip(ctx context.Context, fetch bool) (DefaultTip, error) {
	branch, err := r.DefaultBranch(ctx)
	if err != nil {
		return DefaultTip{}, err
	}
	tip := DefaultTip{Branch: branch, Ref: branch}
	remote, err := r.DefaultRemote(ctx)
	switch {
	case errors.Is(err, ErrNoRemote):
	case err != nil:
		return DefaultTip{}, err
	default:
		if fetch {
			if ferr := r.Fetch(ctx); ferr != nil {
				tip.FetchErr = ferr
			} else {
				tip.Fetched = true
			}
		}
		if ok, rerr := r.refResolves(ctx, "refs/remotes/"+remote+"/"+branch); rerr != nil {
			return DefaultTip{}, rerr
		} else if ok {
			tip.Ref, tip.Remote = remote+"/"+branch, true
		}
	}
	ref := tip.Ref
	if tip.Remote {
		ref = "refs/remotes/" + tip.Ref
	}
	if tip.SHA, err = r.RevParse(ctx, ref); err != nil {
		return DefaultTip{}, err
	}
	return tip, nil
}

// AddDetachedWorktree makes a linked worktree at path with a detached HEAD
// at rev: "git worktree add --detach <path> <sha>". rev is resolved to its
// commit first, so no branch is ever named to git and none is checked out.
// path must be absolute and outside the repository (D-23), and free
// ([ErrPathOccupied] otherwise).
func (r *Repo) AddDetachedWorktree(ctx context.Context, path, rev string) error {
	if !filepath.IsAbs(path) {
		return fmt.Errorf("%w: %q is not absolute", ErrWorktreeInsideRepo, path)
	}
	if isWithin(r.Root, path) {
		return fmt.Errorf("%w: %s is inside %s", ErrWorktreeInsideRepo, path, r.Root)
	}
	sha, err := r.RevParse(ctx, rev)
	if err != nil {
		return err
	}
	if err := checkPathFree(path); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("gitx: creating the worktree's directory: %w", err)
	}
	_, err = r.Git(ctx, "worktree", "add", "--quiet", "--detach", path, sha)
	return err
}

// RemoveDetachedWorktree removes a worktree made by [AddDetachedWorktree],
// whatever is in it: it is a throwaway copy, and anything written there (a
// build directory, a database file) goes with it. A worktree that is
// already gone is not an error; its stale registration is pruned. A
// directory git does not know as a worktree is only removed when it still
// carries a linked worktree's ".git" file or is empty; anything else is
// somebody's directory and fails with [ErrPathOccupied].
func (r *Repo) RemoveDetachedWorktree(ctx context.Context, path string) error {
	if !filepath.IsAbs(path) || isWithin(r.Root, path) {
		return fmt.Errorf("%w: refusing to remove %q", ErrWorktreeInsideRepo, path)
	}
	// Twice: once for a dirty tree, once for a locked one.
	_, err := r.Git(ctx, "worktree", "remove", "--force", "--force", path)
	if err == nil {
		return nil
	}
	if _, serr := os.Lstat(path); serr == nil {
		// git would not remove it: its registration is gone, or the add
		// never finished.
		marker, merr := os.Lstat(filepath.Join(path, ".git"))
		linked := merr == nil && marker.Mode().IsRegular()
		if !linked {
			if free := checkPathFree(path); free != nil {
				return fmt.Errorf("%w (git does not know it as a worktree, so it is left alone)", free)
			}
		}
		if rerr := os.RemoveAll(path); rerr != nil {
			return fmt.Errorf("gitx: removing the worktree %s: %w", path, rerr)
		}
	}
	if _, perr := r.Git(ctx, "worktree", "prune"); perr != nil {
		return perr
	}
	return nil
}
