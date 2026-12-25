package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/skill"
	"github.com/rcverse/envctl/operator-skill"
)

const envctlVersion = "0.6.0"

var skillInput io.Reader = os.Stdin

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
				return options, exit.New(exitUsage, "--agent needs agents or claude\n  envctl skill --dry-run [--agent agents|claude]\n  envctl skill [--agent agents|claude] [--yes] [--force]")
			}
			i++
			options.agent = args[i]
			if options.agent != "agents" && options.agent != "claude" {
				return options, exit.New(exitUsage, "unknown agent %q\n  envctl skill --dry-run [--agent agents|claude]\n  envctl skill [--agent agents|claude] [--yes] [--force]", options.agent)
			}
		default:
			if options.print {
				return options, exit.New(exitUsage, "skill --print takes no installation options\n  envctl skill --print")
			}
			if options.dryRun {
				return options, exit.New(exitUsage, "invalid skill dry-run options\n  envctl skill --dry-run [--agent agents|claude]")
			}
			return options, exit.New(exitUsage, "unknown option %q\n  envctl skill --help", args[i])
		}
	}
	if options.print && len(args) != 1 {
		return options, exit.New(exitUsage, "skill --print takes no installation options\n  envctl skill --print")
	}
	if options.dryRun && (options.yes || options.force || options.print) {
		return options, exit.New(exitUsage, "invalid skill dry-run options\n  envctl skill --dry-run [--agent agents|claude]")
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
		_, err := io.WriteString(stdout, operator.Text)
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return exit.New(exitSystem, "cannot resolve home directory")
	}
	targets, err := skill.Resolve(skill.Targets(home, options.agent))
	if err != nil {
		return err
	}
	if options.dryRun {
		return writeSkillPlanRender(stdout, targets, state, true)
	}
	var differing []string
	changes := false
	for _, target := range targets {
		if target.State == "would_replace" {
			differing = append(differing, target.Path)
		}
		if target.State != "current" {
			changes = true
		}
	}
	if len(differing) != 0 && !options.force {
		return exit.New(exitUsage, "skill installation would replace %s\n  use --force to permit replacement\n  envctl skill --force --yes", strings.Join(differing, ", "))
	}
	if !changes {
		return writeSkillOutcomesRender(stdout, targets, state)
	}
	if noInteraction && !options.yes {
		return exit.New(exitUsage, "skill installation requires --yes with --no-interaction\n  envctl skill --no-interaction --yes")
	}
	if err := writeSkillPlanRender(stdout, targets, state, false); err != nil {
		return err
	}
	if !options.yes {
		if err := confirmSkillInstallationRender(stdout, state); err != nil {
			return err
		}
	}
	if err := skill.Apply(targets); err != nil {
		if state.enabled {
			writePartialSkillOutcome(stdout, targets, state)
		}
		return err
	}
	return writeSkillOutcomesRender(stdout, targets, state)
}

func confirmSkillInstallationRender(stdout io.Writer, state renderState) error {
	if state.enabled {
		r := render.New(stdout, state.colour)
		r.Rule()
		r.Section("↻", "Confirmation")
	}
	if _, err := io.WriteString(stdout, "Install these targets? [y/N] "); err != nil {
		return err
	}
	answer, _ := bufio.NewReader(skillInput).ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
		return nil
	default:
		return exit.New(exitUsage, "skill installation cancelled")
	}
}

func writeSkillPlanRender(stdout io.Writer, targets []skill.Target, state renderState, dryRun bool) error {
	if !state.enabled {
		if _, err := fmt.Fprintf(stdout, "source version: %s\n", envctlVersion); err != nil {
			return err
		}
		return writeSkillLines(stdout, targets)
	}
	r := render.New(stdout, state.colour)
	title := "Skill installation plan"
	if dryRun {
		title = "Preview skill installation"
	}
	r.Header("skill", title)
	r.Message(render.Info, "Bundled skill version: "+envctlVersion+".", "")
	if dryRun {
		r.Line("  This dry run made no changes.")
	}
	r.Rule()
	r.Section("⇩", "Installation targets")
	return writeAttendedSkillTargets(r, targets)
}

func writeSkillOutcomesRender(stdout io.Writer, targets []skill.Target, state renderState) error {
	if !state.enabled {
		return writeSkillLines(stdout, targets)
	}
	changed := 0
	for _, target := range targets {
		if target.State == "installed" {
			changed++
		}
	}
	r := render.New(stdout, state.colour)
	r.Header("skill", "Skill installation result")
	current := len(targets) - changed
	var summary string
	if changed == 0 {
		summary = render.Counted(current, "target was already current", "targets were already current") + "."
	} else {
		summary = "Changed " + render.Counted(changed, "target", "targets") + "."
		if current > 0 {
			summary += " " + render.Counted(current, "was already current", "were already current") + "."
		}
	}
	r.Message(render.OK, summary, "")
	r.Rule()
	r.Section("⇩", "Installation targets")
	return writeAttendedSkillTargets(r, targets)
}

func writePartialSkillOutcome(stdout io.Writer, targets []skill.Target, state renderState) {
	var completed []skill.Target
	for _, target := range targets {
		if target.State == "installed" {
			completed = append(completed, target)
		}
	}
	if len(completed) == 0 {
		return
	}
	r := render.New(stdout, state.colour)
	r.Rule()
	r.Section("✧", "Result")
	r.Message(render.Warn, "Changed "+render.Counted(len(completed), "target", "targets")+" before installation stopped.", "")
	_ = writeAttendedSkillTargets(r, completed)
}

func writeAttendedSkillTargets(r render.Renderer, targets []skill.Target) error {
	for _, target := range targets {
		isLink := target.Kind == "symlink"
		item, label := "a skill copy", "Skill copy"
		if isLink {
			item, label = "a link to the shared skill", "Link"
		}
		var action string
		var kind render.MessageKind
		switch target.State {
		case "create":
			action = "Would install a skill copy."
			if isLink {
				action = "Would create a link to the shared skill."
			}
			kind = render.Info
		case "would_replace":
			action = "Would replace the destination with " + item + "."
			kind = render.Warn
		case "current":
			action = label + " is already current."
			kind = render.OK
		case "installed":
			action = "Installed the " + strings.ToLower(label) + "."
			if target.Replaced {
				action = "Replaced the destination with " + item + "."
			}
			kind = render.OK
		}
		if err := r.Target(kind, action, target.Path, target.LinkTo, target.State == "would_replace"); err != nil {
			return err
		}
	}
	return nil
}

func writeSkillLines(stdout io.Writer, targets []skill.Target) error {
	for _, target := range targets {
		line := fmt.Sprintf("%s %s %s", target.State, target.Kind, target.Path)
		if target.LinkTo != "" {
			line += " -> " + target.LinkTo
		}
		if _, err := fmt.Fprintln(stdout, line); err != nil {
			return err
		}
	}
	return nil
}
