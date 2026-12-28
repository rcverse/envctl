package cli

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/skill"
	"github.com/rcverse/envctl/operator-skill"
)

const envctlVersion = "0.8.0"

var skillInput io.Reader = os.Stdin

type skillOptions struct {
	help   bool
	print  bool
	dryRun bool
	yes    bool
	force  bool
	agent  string
}

// agentFlag repeats the user's choice in a command envctl suggests.
func (options skillOptions) agentFlag() string {
	if options.agent == "" {
		return ""
	}
	return " --agent " + options.agent
}

const dryRunDone = "This was only a preview. Nothing was changed."

const whatSkillIs = "The skill is a page of instructions. It teaches your coding agent to use envctl, and to work with your keys by name."

const skillUsage = "\n  envctl skill --dry-run [--agent agents|claude]\n  envctl skill [--agent agents|claude] [--yes] [--force]"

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
				return options, exit.New(exitUsage, "--agent needs agents or claude"+skillUsage)
			}
			i++
			options.agent = args[i]
			if options.agent != "agents" && options.agent != "claude" {
				return options, exit.New(exitUsage, "unknown agent %q"+skillUsage, options.agent)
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
		return writeSkillPreview(stdout, targets, state, options)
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
		return exit.New(exitUsage, "skill installation would replace %s\n  use --force to permit replacement\n  envctl skill --force --yes", exit.List(differing)).
			Say("Something else is already at %s, so envctl installed nothing.\n  To see what would change: envctl skill%[2]s --dry-run\n  To let envctl replace it: envctl skill%[2]s --force", exit.List(differing), options.agentFlag())
	}
	if !changes {
		return writeSkillOutcomesRender(stdout, targets, state)
	}
	if noInteraction && !options.yes {
		return exit.New(exitUsage, "skill installation requires --yes with --no-interaction\n  envctl skill --no-interaction --yes")
	}
	if err := writeSkillPlanRender(stdout, targets, state); err != nil {
		return err
	}
	if !options.yes {
		if err := confirmSkillInstallationRender(stdout, state); err != nil {
			return err
		}
	}
	if err := skill.Apply(targets); err != nil {
		if state.enabled {
			writePartialSkillOutcome(targets, state)
		}
		return err
	}
	return writeSkillOutcomesRender(stdout, targets, state)
}

func confirmSkillInstallationRender(stdout io.Writer, state renderState) error {
	var err error
	if state.enabled {
		err = state.page.Question("Install the skill?")
	} else {
		_, err = io.WriteString(stdout, "Install these targets? [y/N] ")
	}
	if err != nil {
		return err
	}
	if yes, _ := readYes(skillInput, state, 0); !yes {
		return exit.New(exitUsage, "skill installation cancelled")
	}
	return nil
}

func writeSkillPlanRender(stdout io.Writer, targets []skill.Target, state renderState) error {
	if !state.enabled {
		if _, err := fmt.Fprintf(stdout, "source version: %s\n", envctlVersion); err != nil {
			return err
		}
		return writeSkillLines(stdout, targets)
	}
	state.page.Title("skill", "Install the envctl skill, version "+envctlVersion)
	state.page.Text(whatSkillIs)
	writeSkillPlaces(state.page, targets)
	return state.page.Err()
}

func writeSkillPreview(stdout io.Writer, targets []skill.Target, state renderState, options skillOptions) error {
	if !state.enabled {
		return writeSkillPlanRender(stdout, targets, state)
	}
	state.page.Title("skill", "Preview the envctl skill, version "+envctlVersion)
	state.page.Text(whatSkillIs)
	writeSkillPlaces(state.page, targets)
	state.page.Message(render.Info, dryRunDone)
	if slices.ContainsFunc(targets, func(target skill.Target) bool { return target.State == "would_replace" }) {
		state.page.Detail("To let envctl replace what is there: envctl skill" + options.agentFlag() + " --force")
	}
	return state.page.Err()
}

// writeSkillPlaces says what will happen in each place, before anything does.
func writeSkillPlaces(page render.Page, targets []skill.Target) {
	page.Heading("⇩", "Where it goes", "")
	var rows []render.Row
	for _, target := range targets {
		link := target.Kind == "symlink"
		var words string
		var tone render.MessageKind
		switch target.State {
		case "create":
			words, tone = "will be added", render.OK
			if link {
				words = "will link to the one above"
			}
		case "would_replace":
			words, tone = "will replace what is there", render.Warn
			if link {
				words = "will replace what is there with a link to the one above"
			}
		default:
			words, tone = "is already up to date", render.Info
			if link {
				words = "already links to the one above"
			}
		}
		rows = append(rows, render.Row{Cells: []string{render.Whole(tilde(target.Path)), words}, Tone: tone})
	}
	page.Rows(rows...)
}

func writeSkillOutcomesRender(stdout io.Writer, targets []skill.Target, state renderState) error {
	if !state.enabled {
		return writeSkillLines(stdout, targets)
	}
	page := state.page
	if !slices.ContainsFunc(targets, func(target skill.Target) bool { return target.State == "installed" }) {
		page.Title("skill", "Install the envctl skill, version "+envctlVersion)
		writeSkillPlaces(page, targets)
		page.Message(render.OK, "Nothing to do. The skill is already installed.")
		return page.Err()
	}
	page.Message(render.OK, "envctl installed the skill. "+skillCounts(targets)+".", "If your agent is open, start a new session with it, so that it finds the skill.")
	return page.Err()
}

// skillCounts says what became of each place, without naming it again.
func skillCounts(targets []skill.Target) string {
	var counts []string
	for _, target := range targets {
		thing, same := "1 copy ", "already up to date"
		if target.Kind == "symlink" {
			thing, same = "1 link ", "already right"
		}
		switch {
		case target.Replaced:
			counts = append(counts, thing+"replaced")
		case target.State == "installed":
			counts = append(counts, thing+"added")
		case target.State == "current":
			counts = append(counts, thing+same)
		}
	}
	return strings.Join(counts, ", ")
}

func writePartialSkillOutcome(targets []skill.Target, state renderState) {
	if !slices.ContainsFunc(targets, func(target skill.Target) bool { return target.State == "installed" }) {
		return
	}
	state.page.Message(render.Warn, "envctl installed only a part of the skill. "+skillCounts(targets)+".")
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
