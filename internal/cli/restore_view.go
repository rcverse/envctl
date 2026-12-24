package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/rcverse/envctl/internal/render"
)

// Updating the list for an already-matching Keychain value is work in the
// attended view. The plain contract continues to report it as a skip.
const restoreListUpdate restoreAction = "list update"

var attendedRestoreGroups = []struct {
	action restoreAction
	plan   string
	result string
}{
	{restoreAdd, "Will add", "Added"},
	{restoreOverwrite, "Will overwrite", "Overwritten"},
	{restoreKeep, "Keep current", "Kept current"},
	{restoreSkip, "Already match", "Already matched"},
	{restoreListUpdate, "Will update the credential list", "Updated the credential list"},
	{restoreConflict, "Needs a decision", ""},
	{restoreFailed, "", "Could not finish"},
}

func attendedRestoreAction(item restoreItem, action restoreAction) restoreAction {
	if action == restoreSkip && !item.indexed {
		return restoreListUpdate
	}
	return action
}

func writeRestorePlanSurface(w io.Writer, plan *restorePlan, state renderState, dryRun bool) {
	if !state.enabled {
		writeRestorePlan(w, plan)
		return
	}
	r := render.New(w, state.colour)
	title := "Restore an archive"
	if dryRun {
		title = "Preview a restore"
	}
	r.Header("restore", title)
	additions, updates, decisions, matches := 0, 0, 0, 0
	for _, item := range plan.items {
		switch attendedRestoreAction(item, item.action) {
		case restoreAdd:
			additions++
		case restoreConflict:
			decisions++
		case restoreSkip:
			matches++
		case restoreKeep:
			if !item.indexed {
				updates++
			}
		default:
			updates++
		}
	}
	var summary []string
	if matches == 1 && len(plan.items) == 1 {
		summary = append(summary, "The credential already matches the archive.")
	} else if matches > 0 && matches == len(plan.items) {
		summary = append(summary, fmt.Sprintf("All %d credentials already match the archive.", matches))
	} else {
		if additions > 0 {
			summary = append(summary, render.Counted(additions, "credential to add", "credentials to add")+".")
		}
		if updates > 0 {
			summary = append(summary, render.Counted(updates, "credential to update", "credentials to update")+".")
		}
		if decisions > 0 {
			summary = append(summary, render.Counted(decisions, "credential needs a decision", "credentials need a decision")+".")
		}
		if len(summary) == 0 {
			summary = append(summary, "The plan keeps the current credentials.")
		}
	}
	if dryRun {
		summary = append(summary, "This dry run made no credential changes.")
	}
	r.Message(render.Info, strings.Join(summary, " "), "")
	r.Line("  Destination Keychain service: " + plan.service)
	writeAttendedRestoreGroups(r, plan)
}

func writeAttendedRestoreGroups(r render.Renderer, plan *restorePlan) {
	groups := make(map[restoreAction][]restoreItem)
	for _, item := range plan.items {
		action := attendedRestoreAction(item, item.action)
		groups[action] = append(groups[action], item)
	}
	for _, group := range attendedRestoreGroups {
		items := groups[group.action]
		if len(items) == 0 {
			continue
		}
		r.Rule()
		r.Section("▤", fmt.Sprintf("%s (%d)", group.plan, len(items)))
		for _, item := range items {
			r.Line("  " + item.record.name)
			switch group.action {
			case restoreAdd, restoreConflict, restoreOverwrite, restoreListUpdate:
				writeRestoreSettings(r, item)
			case restoreKeep:
				if !item.indexed {
					r.Line("    Keep the stored value and add its archived delivery setting to the credential list.")
					writeRestoreSettings(r, item)
				}
			}
		}
	}
}

func writeRestoreSettings(r render.Renderer, item restoreItem) {
	if item.exists {
		if item.valueMatches {
			r.Line("    The stored value matches.")
		} else {
			r.Line("    The stored value differs from the archive.")
		}
	}
	current := "no credential list entry"
	if item.indexed {
		current = deliverySetting(item.currentPolicy)
	}
	if !item.exists {
		if item.indexed {
			current += " (Keychain value missing)"
		} else {
			current = "not on this Mac"
		}
	}
	r.Line("    Current: " + current)
	r.Line("    Archive: " + deliverySetting(item.record.policy))
}

func writeAttendedRestoreResult(r render.Renderer, plan *restorePlan, report restoreReport, stampErr error) {
	r.Rule()
	r.Section("✧", "Result")
	if len(report.names[restoreFailed]) > 0 {
		r.Message(render.Fail, "Restore finished with failures.", "")
	} else if stampErr != nil {
		r.Message(render.Warn, "Credential work completed. Backup coverage could not be recorded.", "")
	} else {
		r.Message(render.OK, "Restore complete.", "")
	}
	byName := make(map[string]restoreItem, len(plan.items))
	for _, item := range plan.items {
		byName[item.record.name] = item
	}
	groups := make(map[restoreAction][]restoreItem)
	for action, names := range report.names {
		for _, name := range names {
			item := byName[name]
			shown := attendedRestoreAction(item, action)
			groups[shown] = append(groups[shown], item)
		}
	}
	for _, group := range attendedRestoreGroups {
		items := groups[group.action]
		if len(items) == 0 {
			continue
		}
		r.Rule()
		r.Section("◇", fmt.Sprintf("%s (%d)", group.result, len(items)))
		for _, item := range items {
			r.Line("  " + item.record.name)
			if group.action == restoreKeep && !item.indexed {
				r.Line("    Added to the credential list. The stored value was kept.")
			}
		}
	}
}
