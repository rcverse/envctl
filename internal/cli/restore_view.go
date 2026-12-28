package cli

import (
	"fmt"
	"strings"

	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
)

func restoreTitle(options restoreOptions) string {
	if options.dryRun {
		return "Preview a restore"
	}
	return "Restore a backup"
}

// comparison says how a key in the backup relates to this Mac.
func (item restoreItem) comparison() (string, render.MessageKind) {
	here := scopeName(item.currentPolicy)
	sameScope := item.currentPolicy == item.record.policy
	switch {
	case !item.exists && !item.indexed:
		return "not on this Mac yet", render.OK
	case !item.exists:
		return "this Mac has the name, but its key is missing", render.Warn
	case item.valueMatches && !item.indexed:
		return "this Mac has the same value, but envctl does not list it", render.Warn
	case item.valueMatches && sameScope:
		return "the same on this Mac", render.Info
	case item.valueMatches:
		return "this Mac has the same value, as " + here, render.Warn
	case !item.indexed:
		return "this Mac has a different value, which envctl does not list", render.Warn
	case sameScope:
		return "this Mac has a different value", render.Warn
	default:
		return "this Mac has a different value, as " + here, render.Warn
	}
}

// outcome says what will happen to a key, and the scope it will have afterwards. compared is false when
// the user has not seen how the backup differs.
func (item restoreItem) outcome(compared bool) (store.Policy, string, render.MessageKind) {
	scope, change := item.record.policy, ""
	if item.indexed && item.currentPolicy != scope {
		change = scopeName(item.currentPolicy)
	}
	switch item.action {
	case restoreAdd:
		switch {
		case !item.indexed:
			return scope, "will be added", render.OK
		case change != "":
			return scope, "will get the key that is missing here, and change from " + change, render.Warn
		default:
			return scope, "will get the key that is missing here", render.Warn
		}
	case restoreOverwrite:
		switch {
		case item.valueMatches:
			return scope, "will change from " + change, render.Warn
		case !item.indexed:
			return scope, "will be replaced by the backup's value, and envctl will list it", render.Warn
		case change != "":
			return scope, "will be replaced by the backup's value, and change from " + change, render.Warn
		default:
			return scope, "will be replaced by the backup's value", render.Warn
		}
	}
	if !item.indexed {
		if !item.valueMatches {
			return scope, "keeps its value, not the backup's, and envctl will list it", render.Warn
		}
		return scope, "keeps its value, and envctl will list it", render.Warn
	}
	words := "stays as it is"
	if item.action == restoreKeep && !compared {
		switch {
		case change == "":
			words += "; the backup has a different value"
		case item.valueMatches:
			words += "; the backup has it as " + scopeName(scope)
		default:
			words += "; the backup has a different value, as " + scopeName(scope)
		}
	}
	return item.currentPolicy, words, render.Info
}

// writeRestoreSummary counts how the backup compares with this Mac.
func writeRestoreSummary(page render.Page, plan *restorePlan) {
	counts := map[string]int{}
	const isNew, same, different = "new here", "the same", "different"
	const missing, unlisted = "missing its key here", "here, but not listed by envctl"
	for _, item := range plan.items {
		switch {
		case !item.exists && !item.indexed:
			counts[isNew]++
		case !item.exists:
			counts[missing]++
		case item.valueMatches && !item.indexed:
			counts[unlisted]++
		case item.valueMatches && item.currentPolicy == item.record.policy:
			counts[same]++
		default:
			counts[different]++
		}
	}
	total := len(plan.items)
	var parts []string
	for _, kind := range []string{isNew, same, different, missing, unlisted} {
		switch n := counts[kind]; {
		case n == 0:
		case n == total && n == 1:
			parts = append(parts, "It is "+kind)
		case n == total && n == 2:
			parts = append(parts, "Both are "+kind)
		case n == total:
			parts = append(parts, fmt.Sprintf("All %d are %s", n, kind))
		case n == 1:
			parts = append(parts, "1 is "+kind)
		default:
			parts = append(parts, fmt.Sprintf("%d are %s", n, kind))
		}
	}
	page.Message(render.Info, render.Counted(total, "key", "keys")+" in this backup. "+strings.Join(parts, ", ")+".")
	if plan.service != store.DefaultService {
		page.Detail("Keychain service: " + plan.service)
	}
}

// writeRestoreBackup shows what is in the backup beside what is on this Mac, for a choice to come. The
// keys to choose between stand last, next to the question.
func writeRestoreBackup(page render.Page, plan *restorePlan) {
	writeRestoreSummary(page, plan)
	page.Heading("▤", "In the backup", "")
	var rows []render.Row
	for _, action := range []restoreAction{restoreAdd, restoreSkip, restoreOverwrite, restoreKeep, restoreConflict} {
		for _, item := range plan.items {
			if item.action == action {
				words, tone := item.comparison()
				rows = append(rows, render.Row{Cells: []string{item.record.name, scopeName(item.record.policy), words}, Tone: tone})
			}
		}
	}
	page.Rows(rows...)
}

// writeRestoreOutcomes shows every key with what will happen to it, changes first.
func writeRestoreOutcomes(page render.Page, plan *restorePlan, compared bool) {
	page.Heading("▤", "What will happen", "")
	var rows []render.Row
	for _, action := range []restoreAction{restoreAdd, restoreOverwrite, restoreKeep, restoreSkip} {
		for _, item := range plan.items {
			if item.action == action {
				scope, words, tone := item.outcome(compared)
				rows = append(rows, render.Row{Cells: []string{item.record.name, scopeName(scope), words}, Tone: tone})
			}
		}
	}
	page.Rows(rows...)
}

func askRestore(page render.Page) error { return page.Question("Restore these keys?") }

// writeAttendedRestoreResult counts what happened. Only a key that went wrong is named again.
func writeAttendedRestoreResult(page render.Page, plan *restorePlan, report restoreReport) {
	var added, replaced, changed, listed, left int
	failed := map[string]bool{}
	for _, name := range report.names[restoreFailed] {
		failed[name] = true
	}
	for _, item := range plan.items {
		switch {
		case failed[item.record.name]:
		case item.action == restoreAdd:
			added++
		case item.action == restoreOverwrite && item.valueMatches:
			changed++
		case item.action == restoreOverwrite:
			replaced++
		case !item.indexed:
			listed++
		default:
			left++
		}
	}
	var counts []string
	count := func(n int, one, many string) {
		if n == 0 {
			return
		}
		number := fmt.Sprint(n)
		if len(counts) == 0 {
			number = render.Counted(n, "key", "keys")
		}
		if n > 1 {
			one = many
		}
		counts = append(counts, number+" "+one)
	}
	count(added, "added", "added")
	count(replaced, "replaced", "replaced")
	count(changed, "changed", "changed")
	count(listed, "added to envctl's list", "added to envctl's list")
	count(left, "left as it was", "left as they were")
	count(len(failed), "not restored", "not restored")
	kind, outcome := render.OK, "Restored. "
	switch {
	case len(failed) > 0:
		kind, outcome = render.Fail, "envctl could not restore every key. "
	case left == len(plan.items):
		outcome = "Nothing had to change. "
	}
	page.Message(kind, outcome+strings.Join(counts, ", ")+".")
	var rows []render.Row
	for _, name := range report.names[restoreFailed] {
		rows = append(rows, render.Row{Kind: render.Fail, Cells: []string{name, "was not restored"}})
	}
	page.Rows(rows...)
}
