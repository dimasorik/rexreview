package tui

import (
	"context"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/dimasorik/rexreview/vcs"
)

const branchTimeout = 5 * time.Second

type branchesMsg struct {
	kind     overlayKind // overlayBase or overlaySource
	branches []string
	err      error
}

func (m *model) openBasePicker() tea.Cmd {
	if m.baseFromFlag && m.tab != tabPR {
		m.flash("the -base flag sets the base")
		return nil
	}
	return m.openBranchPicker(overlayBase)
}

func (m *model) openSourcePicker() tea.Cmd { return m.openBranchPicker(overlaySource) }

func (m *model) openBranchPicker(kind overlayKind) tea.Cmd {
	if m.onPRTab() {
		return nil
	}
	repo := m.repo
	return m.timed(branchTimeout, "branch list", func(ctx context.Context) tea.Msg {
		branches, err := repo.Branches(ctx, kind == overlaySource)
		return branchesMsg{kind: kind, branches: branches, err: err}
	})
}

func (m *model) onBranches(msg branchesMsg) {
	if msg.err != nil {
		m.flash("branch list failed: " + msg.err.Error())
		return
	}
	switch {
	case m.overlay != nil || m.tab == tabPR:
		return
	case m.mode != modeNormal:
		// A picker on top of the comment box could hide it and lose the
		// comment.
		pick, what := m.keys.BasePick, "base"
		if msg.kind == overlaySource {
			pick, what = m.keys.SourcePick, "source"
		}
		m.flash("close the box, then press " + firstKey(pick) + " to pick a " + what)
		return
	}
	if msg.kind == overlaySource {
		m.openOverlay(m.sourceOverlay(msg.branches))
		return
	}
	ov := newOverlay(overlayBase, "base branch for the branch scope (or type any ref)")
	prBase := ""
	if pr := m.pr.pr; pr != nil && pr.State == vcs.PROpen {
		prBase = pr.Base
	}
	defaultBase := strings.TrimPrefix(m.defaultBase, "origin/")
	current := strings.TrimPrefix(m.base, "origin/")
	// Each group keeps the order of msg.branches, which is newest first.
	var groups [3][]overlayItem
	for _, b := range msg.branches {
		var tags []string
		name, g := strings.TrimPrefix(b, "origin/"), 2
		if name == prBase {
			tags, g = append(tags, "pr base"), 0
		}
		if name == defaultBase {
			tags, g = append(tags, "default"), min(g, 1)
		}
		if name == current {
			tags = append(tags, "current")
		}
		groups[g] = append(groups[g], overlayItem{label: b, id: b, tag: strings.Join(tags, " ")})
	}
	ov.setItems(slices.Concat(groups[:]...))
	m.openOverlay(ov)
}

// sourceOverlay lists the local x beside origin/x, because either can have
// commits that the other does not.
func (m *model) sourceOverlay(branches []string) *overlay {
	ov := newOverlay(overlaySource, "source branch to compare with "+m.base+" (or type any ref)")
	items := []overlayItem{{label: "working tree", detail: "the checkout, with uncommitted changes"}}
	for _, b := range branches {
		items = append(items, overlayItem{label: b, id: b})
	}
	for i := range items {
		if items[i].id == m.source {
			items[i].tag = "current"
		}
	}
	ov.setItems(items)
	return ov
}

// pickedRef prefers a valid typed ref, such as a tag, over the first match.
// A match that the user moves the cursor to wins over the typed text.
func (m *model) pickedRef(it *overlayItem) (ref string, ok bool) {
	ctx, done := m.gitContext("ref resolve")
	defer done(nil)
	ref = strings.TrimSpace(m.overlay.input.Value())
	_, err := m.repo.ResolveRev(ctx, ref)
	if it != nil && (ref == "" || err != nil || m.overlay.cur > 0) {
		ref = it.id
		_, err = m.repo.ResolveRev(ctx, ref)
	}
	return ref, ref != "" && err == nil
}
