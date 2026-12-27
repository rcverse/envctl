package cli

import (
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/projects"
	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/startup"
	"github.com/rcverse/envctl/internal/store"
)

func cmdScan(s *store.Store, args []string, stdout io.Writer, state renderState, noInteraction bool) error {
	if len(args) > 1 {
		return exit.New(exitUsage, "scan expects at most one folder\n  envctl scan FOLDER")
	}
	folder := "."
	if len(args) == 1 {
		if folder = args[0]; strings.HasPrefix(folder, "-") {
			return exit.New(exitUsage, "unknown option %q\n  envctl scan --help", folder)
		}
	}
	if !migrateSupported {
		return exit.New(exitUsage, "scan works on macOS only")
	}
	if !choosingScreen(stdout, state, noInteraction) {
		return exit.New(exitUsage, "scan is a screen for you to use in your own terminal\n  Open one and run: envctl scan FOLDER")
	}
	home, err := migrateHome()
	if err != nil || home == "" {
		return exit.New(exitSystem, "cannot resolve the home folder")
	}
	if folder, err = filepath.Abs(folder); err != nil {
		return exit.New(exitSystem, "cannot resolve the current folder")
	}
	shown := projects.Show(folder, home)
	if info, err := os.Stat(folder); err != nil || !info.IsDir() {
		return exit.New(exitUsage, "there is no folder at %s\n  envctl scan FOLDER", shown)
	}
	t := &keyTask{store: s, stdout: stdout, state: state, page: state.page}
	t.page.Title("scan", "Find your own keys in your projects")
	t.page.Message(render.Info, "Looking for .env files in "+render.Whole(shown)+". To stop, press Ctrl-C.")
	found, err := projects.Find(folder, home)
	if err != nil {
		return exit.New(exitSystem, "cannot read the folder %s", shown)
	}
	return t.scan(found)
}

func (t *keyTask) scan(found *projects.Found) error {
	index, err := t.store.ReadIndex()
	if err != nil {
		return err
	}
	names := slices.Sorted(maps.Keys(index))
	index, values, err := t.saved(names)
	if err != nil {
		return err
	}
	// One listing, because asking for each name of a file would hold the user up. A save looks again.
	unlisted, _ := keychainNames(t.store, nil)
	if found.Files == 0 {
		t.page.Message(render.Info, "No .env files there.")
	} else {
		t.page.Message(render.Info, render.Counted(found.Files, "file", "files")+" read in "+render.Counted(found.Projects, "project", "projects")+". envctl does not change them.")
	}

	var held []string // the names of saved keys that a file still has
	holds := map[string]bool{}
	for _, name := range names {
		if value, inKeychain := values[name]; inKeychain && index[name] != "" {
			holds[value] = true
			if len(found.Places(value)) > 0 {
				held = append(held, name)
			}
		}
	}
	rows, others, kept, left := sortFound(found, index, values, holds, unlisted)

	switch {
	case len(rows) > 0:
		has, own := " has", "it is"
		if len(rows) > 1 {
			has, own = " have", "they are"
		}
		t.page.Message(render.Info, render.Counted(len(rows), "key", "keys")+has+" the same value in several projects, so "+own+" probably your own.")
	case len(others) > 0 && len(held) > 0:
		t.page.Message(render.Info, "No other key has the same value in two projects.")
	case len(others) > 0:
		t.page.Message(render.Info, "No key has the same value in two projects.")
	case len(held) > 0:
		t.page.Message(render.Info, "No other keys to save there.")
	default:
		if found.Files > 0 {
			t.page.Message(render.Info, "No keys to save there.")
		}
		t.page.Detail("envctl reads only files named .env or .env.something. To look in another folder:")
		t.page.Detail("envctl scan FOLDER")
	}
	t.copies("Saved, and still in your projects", found, held, values)
	if len(kept) > 0 {
		t.page.Heading("▤", "envctl keeps its own value", "")
		t.page.Rows(kept...)
		t.page.Message(render.Info, "These projects have another value under the name of a saved key. envctl does not replace the saved one.")
	}
	t.leftForYou(left)
	if len(rows)+len(others) == 0 {
		t.afterwards(held, nil)
		return nil
	}

	p := &picker{title: "Choose what to save", rows: rows, others: others, scopes: true, single: true, more: func(n int) string {
		return render.Counted(n, "key that only one project uses.", "keys that only one project uses.")
	}, only: func(n int) string {
		return render.Counted(n, "key, in only one project.", "keys, each in only one project.")
	}}
	err = p.run(t)
	chosen := p.chosen()
	if len(rows) == 0 && len(chosen) == 0 {
		t.afterwards(held, nil)
		return nil // Nothing was recommended, so leaving is not a cancellation.
	}
	if err == nil && len(chosen) == 0 {
		err = errNothingTicked
	}
	if err == nil {
		t.page.Heading("▤", "Save to your Keychain", "")
		var plan []render.Row
		for _, row := range chosen {
			plan = append(plan, render.Row{Cells: []string{row.name, scopeName(row.policy)}})
		}
		t.page.Rows(plan...)
	}
	hold := holdSignals()
	defer hold.release()
	if err == nil {
		question := "Save this key?"
		if len(chosen) > 1 {
			question = fmt.Sprintf("Save these %d keys?", len(chosen))
		}
		err = t.confirm(question + " Your projects stay as they are.")
	}
	if err != nil {
		t.page.Message(stopKind(err), err.Error()+" Nothing was saved.")
		return childExitCode(exitUsage)
	}
	var saved []string
	for _, row := range t.save(chosen, "saved", hold) {
		saved, values[row.name] = append(saved, row.name), row.key.Value
	}
	t.copies("Still in your projects", found, saved, values)
	t.afterwards(saved, found)
	if t.copied {
		mutationFreshnessResult(t.store, t.stdout, t.state, nil)
	}
	return t.finish()
}

// sortFound sorts the keys of the files into those to offer, first the recommended ones, and those that envctl keeps or
// leaves alone.
func sortFound(found *projects.Found, index map[string]store.Policy, values map[string]string, holds map[string]bool, unlisted []string) (rows, others []*migrateRow, kept []render.Row, left []startup.Left) {
	left = slices.Clone(found.Left)
	type rival struct { // one of the values under a name
		*migrateRow
		projects int
	}
	byName := map[string][]rival{}
	for _, key := range found.Keys {
		if holds[key.Value] {
			continue
		}
		row := &migrateRow{name: key.Name, key: &startup.Key{Name: key.Name, Value: key.Value}, policy: store.Hidden, projects: projectList(key.Projects)}
		policy, listed := index[key.Name]
		value, inKeychain := values[key.Name]
		row.seen = store.Seen{Value: value, Found: inKeychain}
		switch {
		case inKeychain && listed:
			kept = append(kept, render.Row{Cells: []string{key.Name, row.projects}, Tone: render.Info})
			continue
		case !listed && slices.Contains(unlisted, key.Name):
			left = append(left, startup.Left{Name: key.Name, Place: found.Places(key.Value)[0], Reason: "Your Keychain holds it, but envctl's list doesn't. Run: envctl doctor"})
			continue
		case listed:
			row.state, row.policy = migrateMissing, policy
		}
		if len(key.Others) > 0 {
			row.also = "Also called " + someOf(key.Others) + "."
		}
		if len(key.Projects) > 1 {
			rows = append(rows, row)
		} else {
			others = append(others, row)
		}
		// The keys in most projects come first.
		row.ticked = len(key.Projects) > 1 && len(byName[key.Name]) == 0
		byName[key.Name] = append(byName[key.Name], rival{row, len(key.Projects)})
	}
	for _, rivals := range byName {
		if len(rivals) > 1 {
			rivals[0].ticked = rivals[0].ticked && rivals[0].projects > rivals[1].projects
			rivals[0].clash = fmt.Sprintf("%d different values have this name. You can save one.", len(rivals))
		}
	}
	return rows, others, kept, left
}

// someOf keeps a list of names short enough for one row.
func someOf(names []string) string {
	const shown = 3
	if len(names) <= shown {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(names[:shown], ", "), len(names)-shown)
}

func projectList(names []string) string {
	if len(names) == 1 {
		return names[0]
	}
	return fmt.Sprintf("%d projects: %s", len(names), strings.Join(names, ", "))
}

// copies lists every line that still holds each of these keys.
func (t *keyTask) copies(title string, found *projects.Found, names []string, values map[string]string) {
	if len(names) == 0 {
		return
	}
	t.page.Heading("▤", title, "")
	var rows []render.Row
	for _, name := range names {
		row := render.Row{Cells: []string{name}}
		for _, place := range found.Places(values[name]) {
			row.More = append(row.More, render.Whole(place.String()))
		}
		rows = append(rows, row)
	}
	t.page.Rows(rows...)
}

// afterwards says how to use a saved key in place of the old lines, and what stays true until those are gone.
func (t *keyTask) afterwards(names []string, found *projects.Found) {
	if len(names) == 0 {
		return
	}
	t.page.Heading("→", "Next", "")
	t.page.Text("Start a program with its key:")
	t.page.Detail("envctl run --only " + names[0] + " -- COMMAND")
	if found != nil {
		for _, key := range found.Keys {
			if key.Name == names[0] && len(key.Others) > 0 {
				t.page.Text("In a project that calls it " + key.Others[0] + ":")
				t.page.Detail("envctl run --only " + key.Others[0] + "=" + key.Name + " -- COMMAND")
			}
		}
	}
	t.page.Text("To test it without the old line, put a # in front of that line and start the program again. If it works, delete the line. If not, it reads only its .env file, so take the # away.")
	t.page.Message(render.Warn, "Until the line is gone, any program or agent that can read the file can read the key.")
}
