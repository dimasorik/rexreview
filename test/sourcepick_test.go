package test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/dimasorik/rexreview/internal/testgit"
)

// addOther adds the branch other from main, with one new file, and goes
// back to the branch that was checked out.
func addOther(t *testing.T, repo string) {
	t.Helper()
	testgit.Git(t, repo, "checkout", "-qb", "other", "main")
	testgit.WriteFile(t, repo, "other.go", "package a\n\nvar Other = 3\n")
	commitAll(t, repo)
	testgit.Git(t, repo, "checkout", "-q", "-")
}

func TestSourcePick(t *testing.T) {
	t.Parallel()
	repo := newRepo(t)
	testgit.Git(t, repo, "stash", "-q")
	addOther(t, repo)
	testgit.Git(t, repo, "stash", "pop", "-q")
	testgit.Git(t, repo, "update-ref", "refs/remotes/origin/other", "other")
	tm := start(t, repo, opts{width: 160})
	tm.waitFor("Changes (2)")

	tm.keys("H")
	s := tm.waitFor("source branch to compare with main", "working tree", "origin/other")
	if len(lines(s, "uncommitted changes  current")) != 1 {
		t.Errorf("the working tree is not tagged as current. The screen shows:\n%s", s)
	}
	tm.typed("other")
	tm.keys("enter")
	tm.waitFor("other ▾ vs main", "Changes (1)", "A other.go", "var Other = 3")

	// The base changes without a change of the source.
	tm.keys("B")
	tm.waitFor("base branch for the branch scope")
	tm.typed("feat")
	tm.keys("enter")
	tm.waitFor("other ▾ vs feat", "Changes (1)", "A other.go")

	// A comment on the source branch does not show on the working tree.
	tm.keys("]", "c")
	tm.waitFor("enter save")
	tm.typed("on other")
	tm.keys("enter")
	tm.waitFor("💬 on other")

	// A new commit on the source branch shows without a key press.
	tree := testgit.Git(t, repo, "rev-parse", "feat^{tree}")
	c := testgit.Git(t, repo, "commit-tree", "-p", "other", "-m", "more", strings.TrimSpace(tree))
	testgit.Git(t, repo, "update-ref", "refs/heads/other", strings.TrimSpace(c))
	tm.waitGone("A other.go")

	tm.click("other ▾", 1)
	tm.waitFor("source branch to compare with feat")
	tm.typed("nosuchref")
	tm.keys("enter")
	tm.waitFor("no such ref: nosuchref", "other ▾ vs feat")

	tm.keys("H")
	tm.waitFor("source branch to compare with feat")
	tm.keys("enter") // the working tree is first
	tm.waitFor("Changes (2)", "M a.go")
	tm.waitGone("other ▾")
}

// TestSourcePickInSubmodule compares two branches of a submodule, neither
// of which is checked out.
func TestSourcePickInSubmodule(t *testing.T) {
	t.Parallel()
	src := newRepo(t)
	testgit.Git(t, src, "stash", "-q")
	addOther(t, src)
	testgit.Git(t, src, "checkout", "-q", "main")
	top := filepath.Join(filepath.Dir(src), "top")
	testgit.InitRepo(t, top)
	testgit.WriteFile(t, top, "outer.txt", "one\n")
	commitAll(t, top)
	testgit.Git(t, top, "-c", "protocol.file.allow=always", "submodule", "add", "-q", src, "svc")
	commitAll(t, top)
	testgit.WriteFile(t, filepath.Join(top, "svc"), "draft.txt", "draft\n")

	tm := start(t, top, opts{width: 160})
	tm.waitFor("Changes (0)")
	tm.keys("R")
	tm.waitFor("review which repository?", "svc")
	tm.keys("k", "enter") // svc has changes, so it is above top
	tm.waitFor("A draft.txt")
	tm.keys("b")
	tm.waitFor("vs origin/main", "A draft.txt")
	tm.keys("H")
	tm.waitFor("source branch to compare with origin/main", "origin/other", "origin/feat")
	tm.typed("origin/other")
	tm.keys("enter")
	tm.waitFor("origin/other ▾ vs origin/main", "Changes (1)", "A other.go")
	tm.waitGone("draft.txt")
	tm.keys("B")
	tm.waitFor("base branch for the branch scope")
	tm.typed("origin/feat")
	tm.keys("enter")
	tm.waitFor("origin/other ▾ vs origin/feat", "Changes (1)", "A other.go")
}
