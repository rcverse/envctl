package main

import (
	"bufio"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const envctlVersion = "0.4.1"

//go:embed operator-skill/SKILL.md
var operatorSkill string

var skillInput io.Reader = os.Stdin
var skillBeforeTargetRecheck = func(skillTarget) error { return nil }
var skillRename = os.Rename
var skillRemoveAll = os.RemoveAll

type skillTarget struct {
	path        string
	kind        string
	linkTo      string
	state       string
	fingerprint string
	replaced    bool
}

type skillOptions struct {
	help   bool
	print  bool
	dryRun bool
	yes    bool
	force  bool
	agent  string
}

func parseSkillOptions(args []string) (skillOptions, error) {
	var options skillOptions
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		options.help = true
		return options, nil
	}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--print":
			options.print = true
		case "--dry-run":
			options.dryRun = true
		case "--yes":
			options.yes = true
		case "--force":
			options.force = true
		case "--agent":
			if i+1 == len(args) {
				return options, failf(exitUsage, "--agent needs agents or claude\n  envctl skill --dry-run [--agent agents|claude]\n  envctl skill [--agent agents|claude] [--yes] [--force]")
			}
			i++
			options.agent = args[i]
			if options.agent != "agents" && options.agent != "claude" {
				return options, failf(exitUsage, "unknown agent %q\n  envctl skill --dry-run [--agent agents|claude]\n  envctl skill [--agent agents|claude] [--yes] [--force]", options.agent)
			}
		default:
			if options.print {
				return options, failf(exitUsage, "skill --print takes no installation options\n  envctl skill --print")
			}
			if options.dryRun {
				return options, failf(exitUsage, "invalid skill dry-run options\n  envctl skill --dry-run [--agent agents|claude]")
			}
			return options, failf(exitUsage, "unknown option %q\n  envctl skill --help", args[i])
		}
	}
	if options.print && len(args) != 1 {
		return options, failf(exitUsage, "skill --print takes no installation options\n  envctl skill --print")
	}
	if options.dryRun && (options.yes || options.force || options.print) {
		return options, failf(exitUsage, "invalid skill dry-run options\n  envctl skill --dry-run [--agent agents|claude]")
	}
	return options, nil
}

func cmdSkillRender(args []string, stdout io.Writer, state renderState, noInteraction bool) error {
	options, err := parseSkillOptions(args)
	if err != nil {
		return err
	}
	if options.help {
		_, err := io.WriteString(stdout, skillHelp)
		return err
	}
	if options.print {
		_, err := io.WriteString(stdout, operatorSkill)
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return failf(exitSystem, "cannot resolve home directory")
	}
	targets, err := resolveSkillTargets(skillTargets(home, options.agent))
	if err != nil {
		return err
	}
	if options.dryRun {
		return writeSkillPlanRender(stdout, targets, state, true)
	}
	var differing []string
	changes := false
	for _, target := range targets {
		if target.state == "would_replace" {
			differing = append(differing, target.path)
		}
		if target.state != "current" {
			changes = true
		}
	}
	if len(differing) != 0 && !options.force {
		return failf(exitUsage, "skill installation would replace %s\n  use --force to permit replacement\n  envctl skill --force --yes", strings.Join(differing, ", "))
	}
	if !changes {
		return writeSkillOutcomesRender(stdout, targets, state)
	}
	if noInteraction && !options.yes {
		return failf(exitUsage, "skill installation requires --yes with --no-interaction\n  envctl skill --no-interaction --yes")
	}
	if err := writeSkillPlanRender(stdout, targets, state, false); err != nil {
		return err
	}
	if !options.yes {
		if err := confirmSkillInstallationRender(stdout, state); err != nil {
			return err
		}
	}
	if err := applySkillPlan(targets); err != nil {
		if state.enabled {
			writePartialSkillOutcome(stdout, targets, state)
		}
		return err
	}
	return writeSkillOutcomesRender(stdout, targets, state)
}

func applySkillPlan(targets []skillTarget) error {
	for i := range targets {
		if err := skillBeforeTargetRecheck(targets[i]); err != nil {
			return failf(exitSystem, "cannot recheck skill target %s", targets[i].path)
		}
		state, fingerprint, err := inspectSkillTarget(targets[i])
		if err != nil {
			return err
		}
		if state != targets[i].state || fingerprint != targets[i].fingerprint {
			message := "skill target changed since the installation plan: %s\n  create a fresh plan with envctl skill --dry-run"
			if state == "would_replace" {
				message += "\n  foreign content requires explicit --force after review"
			}
			return failf(exitUsage, message, targets[i].path)
		}
		if targets[i].state == "current" {
			continue
		}
		if err := installSkillTarget(targets[i]); err != nil {
			return err
		}
		targets[i].replaced = targets[i].state == "would_replace"
		targets[i].state = "installed"
	}
	return nil
}

func confirmSkillInstallationRender(stdout io.Writer, state renderState) error {
	if state.enabled {
		r := newLineRenderer(stdout, state.colour)
		r.rule()
		r.section("↻", "Confirmation")
	}
	if _, err := io.WriteString(stdout, "Install these targets? [y/N] "); err != nil {
		return err
	}
	answer, _ := bufio.NewReader(skillInput).ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
		return nil
	default:
		return failf(exitUsage, "skill installation cancelled")
	}
}

func skillTargets(home, agent string) []skillTarget {
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	claude := filepath.Join(home, ".claude", "skills", "envctl")
	switch agent {
	case "agents":
		return []skillTarget{{path: shared, kind: "copy", state: "create"}}
	case "claude":
		return []skillTarget{{path: claude, kind: "copy", state: "create"}}
	default:
		return []skillTarget{
			{path: shared, kind: "copy", state: "create"},
			{path: claude, kind: "symlink", linkTo: shared, state: "create"},
		}
	}
}

func resolveSkillTargets(targets []skillTarget) ([]skillTarget, error) {
	for i := range targets {
		state, fingerprint, err := inspectSkillTarget(targets[i])
		if err != nil {
			return nil, err
		}
		targets[i].state = state
		targets[i].fingerprint = fingerprint
	}
	return targets, nil
}

func inspectSkillTarget(target skillTarget) (string, string, error) {
	fingerprint, err := fingerprintSkillTarget(target.path)
	if err != nil {
		return "", "", failf(exitSystem, "cannot inspect skill target %s", target.path)
	}
	info, err := os.Lstat(target.path)
	if os.IsNotExist(err) {
		return "create", fingerprint, nil
	}
	if err != nil {
		return "", "", failf(exitSystem, "cannot inspect skill target %s", target.path)
	}
	if target.kind == "symlink" {
		if info.Mode()&os.ModeSymlink == 0 {
			return "would_replace", fingerprint, nil
		}
		// A link is current when the directory the filesystem reaches through it, relative or
		// absolute, chained or not, is the installed copy itself; a dangling link is not.
		reached, reachedErr := os.Stat(target.path)
		installed, installedErr := os.Stat(target.linkTo)
		if reachedErr == nil && installedErr == nil && os.SameFile(reached, installed) {
			return "current", fingerprint, nil
		}
		return "would_replace", fingerprint, nil
	}
	if !info.IsDir() {
		return "would_replace", fingerprint, nil
	}
	entries, err := os.ReadDir(target.path)
	if err != nil {
		return "", "", failf(exitSystem, "cannot inspect skill target %s", target.path)
	}
	if len(entries) != 1 || entries[0].Name() != "SKILL.md" {
		return "would_replace", fingerprint, nil
	}
	content, err := os.ReadFile(filepath.Join(target.path, "SKILL.md"))
	if err != nil {
		return "", "", failf(exitSystem, "cannot inspect skill target %s", target.path)
	}
	if string(content) == operatorSkill {
		return "current", fingerprint, nil
	}
	return "would_replace", fingerprint, nil
}

func fingerprintSkillTarget(root string) (string, error) {
	if _, err := os.Lstat(root); os.IsNotExist(err) {
		return "missing", nil
	}
	hash := sha256.New()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(hash, "%q\x00%s\x00%d\x00", relative, info.Mode(), info.Size()); err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			linkTo, err := os.Readlink(path)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(hash, "%q\x00", linkTo)
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(hash, file)
		closeErr := file.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func installSkillTarget(target skillTarget) (result error) {
	parent := filepath.Dir(target.path)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return failf(exitSystem, "cannot install skill target %s", target.path)
	}
	staging, err := os.MkdirTemp(parent, ".envctl-install-")
	if err != nil {
		return failf(exitSystem, "cannot install skill target %s", target.path)
	}
	priorLocation := ""
	retainStaging := false
	defer func() {
		if retainStaging {
			return
		}
		if err := skillRemoveAll(staging); err != nil {
			detail := fmt.Sprintf("cleanup failed; staging retained at %s", staging)
			if priorLocation != "" {
				detail += fmt.Sprintf("; prior target location: %s", priorLocation)
			}
			if result == nil {
				result = failf(exitSystem, "skill target installed at %s, but %s", target.path, detail)
				return
			}
			result = failf(exitSystem, "%s; %s", strings.TrimPrefix(result.Error(), "envctl: "), detail)
		}
	}()
	staged := filepath.Join(staging, "target")
	switch target.kind {
	case "copy":
		if err := os.Mkdir(staged, 0o755); err != nil {
			return failf(exitSystem, "cannot install skill target %s", target.path)
		}
		if err := os.WriteFile(filepath.Join(staged, "SKILL.md"), []byte(operatorSkill), 0o644); err != nil {
			return failf(exitSystem, "cannot install skill target %s", target.path)
		}
	case "symlink":
		if err := os.Symlink(target.linkTo, staged); err != nil {
			return failf(exitSystem, "cannot install skill target %s", target.path)
		}
	}
	previous := filepath.Join(staging, "previous")
	if _, err := os.Lstat(target.path); err == nil {
		priorLocation = target.path
		if err := skillRename(target.path, previous); err != nil {
			return failf(exitSystem, "cannot install skill target %s", target.path)
		}
		priorLocation = previous
	} else if !os.IsNotExist(err) {
		return failf(exitSystem, "cannot install skill target %s", target.path)
	} else {
		previous = ""
	}
	if err := skillRename(staged, target.path); err != nil {
		if previous != "" {
			if rollbackErr := skillRename(previous, target.path); rollbackErr != nil {
				retainStaging = true
				return failf(exitSystem, "cannot install skill target %s; rollback failed; prior target preserved at %s", target.path, previous)
			}
			priorLocation = target.path
			return failf(exitSystem, "cannot install skill target %s; prior target restored at %s", target.path, target.path)
		}
		return failf(exitSystem, "cannot install skill target %s", target.path)
	}
	return nil
}

func writeSkillPlanRender(stdout io.Writer, targets []skillTarget, state renderState, dryRun bool) error {
	if !state.enabled {
		if _, err := fmt.Fprintf(stdout, "source version: %s\n", envctlVersion); err != nil {
			return err
		}
		return writeSkillLines(stdout, targets)
	}
	r := newLineRenderer(stdout, state.colour)
	title := "Skill installation plan"
	if dryRun {
		title = "Preview skill installation"
	}
	r.header("skill", title)
	r.message(messageInfo, "Bundled skill version: "+envctlVersion+".", "")
	if dryRun {
		r.line("  This dry run made no changes.")
	}
	r.rule()
	r.section("⇩", "Installation targets")
	return writeAttendedSkillTargets(r, targets)
}

func writeSkillOutcomesRender(stdout io.Writer, targets []skillTarget, state renderState) error {
	if !state.enabled {
		return writeSkillLines(stdout, targets)
	}
	changed := 0
	for _, target := range targets {
		if target.state == "installed" {
			changed++
		}
	}
	r := newLineRenderer(stdout, state.colour)
	r.header("skill", "Skill installation result")
	current := len(targets) - changed
	var summary string
	if changed == 0 {
		summary = counted(current, "target was already current", "targets were already current") + "."
	} else {
		summary = "Changed " + counted(changed, "target", "targets") + "."
		if current > 0 {
			summary += " " + counted(current, "was already current", "were already current") + "."
		}
	}
	r.message(messageOK, summary, "")
	r.rule()
	r.section("⇩", "Installation targets")
	return writeAttendedSkillTargets(r, targets)
}

func writePartialSkillOutcome(stdout io.Writer, targets []skillTarget, state renderState) {
	var completed []skillTarget
	for _, target := range targets {
		if target.state == "installed" {
			completed = append(completed, target)
		}
	}
	if len(completed) == 0 {
		return
	}
	r := newLineRenderer(stdout, state.colour)
	r.rule()
	r.section("✧", "Result")
	r.message(messageWarn, "Changed "+counted(len(completed), "target", "targets")+" before installation stopped.", "")
	_ = writeAttendedSkillTargets(r, completed)
}

func writeAttendedSkillTargets(r lineRenderer, targets []skillTarget) error {
	for _, target := range targets {
		isLink := target.kind == "symlink"
		item, label := "a skill copy", "Skill copy"
		if isLink {
			item, label = "a link to the shared skill", "Link"
		}
		var action, icon string
		var colour string
		switch target.state {
		case "create":
			action = "Would install a skill copy."
			if isLink {
				action = "Would create a link to the shared skill."
			}
			icon, colour = "•", r.p.meta
		case "would_replace":
			action = "Would replace the destination with " + item + "."
			icon, colour = "⚠", r.p.warn
		case "current":
			action = label + " is already current."
			icon, colour = "✓", r.p.ok
		case "installed":
			action = "Installed the " + strings.ToLower(label) + "."
			if target.replaced {
				action = "Replaced the destination with " + item + "."
			}
			icon, colour = "✓", r.p.ok
		}
		if _, err := fmt.Fprintf(r.w, "  %s %s\n    Destination: %s\n", r.paint(colour, icon), action, target.path); err != nil {
			return err
		}
		if isLink {
			if _, err := fmt.Fprintln(r.w, "    Link to: "+target.linkTo); err != nil {
				return err
			}
		}
		if target.state == "would_replace" {
			if _, err := fmt.Fprintln(r.w, "    Replacement requires --force."); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeSkillLines(stdout io.Writer, targets []skillTarget) error {
	for _, target := range targets {
		line := fmt.Sprintf("%s %s %s", target.state, target.kind, target.path)
		if target.linkTo != "" {
			line += " -> " + target.linkTo
		}
		if _, err := fmt.Fprintln(stdout, line); err != nil {
			return err
		}
	}
	return nil
}
