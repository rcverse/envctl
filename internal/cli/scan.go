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
	index, values, err := t.saved(nil)
	if err != nil {
		return err
	}
	names := slices.Sorted(maps.Keys(index))
	// One listing, because asking for each name of a file would hold the user up. A save looks again.
	unlisted, err := keychainNames(t.store, nil)
	if err != nil {
		return exit.New(exitSystem, "cannot list the Keychain\n  envctl doctor")
	}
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
	rows, others, kept, left := t.sortFound(found, index, values, holds, unlisted)

	switch {
	case len(rows) > 0:
		has := " has"
		if len(rows) > 1 {
			has = " have"
		}
		t.page.Message(render.Info, render.Counted(len(rows), "key", "keys")+has+" the same value in several projects. That usually means a key is yours, not the project's, and worth saving in envctl.")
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
	t.copies("Already in envctl, but also in your files", found, held, values)
	if len(kept) > 0 {
		t.page.Heading("▤", "Same name, different value", "")
		t.page.Rows(kept...)
		held := "envctl already has a key with this name, but with a different value. That key stays as it is."
		if len(kept) > 1 {
			held = "envctl already has keys with these names, but with different values. Those keys stay as they are."
		}
		t.page.Message(render.Info, held)
	}
	t.leftForYou(left)
	if len(rows)+len(others) == 0 {
		t.afterwards(held, nil)
		return nil
	}

	p := &picker{title: "Choose what to save", rows: rows, others: others, scopes: true, single: true, shell: shellGets + ", once ~/.zshrc has envctl's loading line", more: func(n int) string {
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
			plan = append(plan, render.Row{Cells: []string{row.name, scopeName(row.policy)}, More: []string{"From " + row.from}})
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
	// The user may have changed the files while the list stood there.
	found.Reread()
	chosen = slices.DeleteFunc(chosen, func(row *migrateRow) bool {
		gone := !found.Sets(row.key.Value)
		if gone {
			t.failed = true
			t.page.Message(render.Warn, row.name+" was not saved. Your files no longer hold that value.")
		}
		return gone
	})
	var saved []string
	for _, row := range t.save(chosen, "saved", hold) {
		saved, values[row.name] = append(saved, row.name), row.key.Value
	}
	t.copies("Old copies still in your files", found, saved, values)
	t.afterwards(saved, found)
	if t.copied {
		mutationFreshnessResult(t.store, t.stdout, t.state, nil)
	}
	return t.finish()
}

// sortFound sorts the keys of the files into those to offer, first the recommended ones, and those that envctl keeps or
// leaves alone.
func (t *keyTask) sortFound(found *projects.Found, index map[string]store.Policy, values map[string]string, holds map[string]bool, unlisted []string) (rows, others []*migrateRow, kept []render.Row, left []startup.Left) {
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
		for _, name := range append([]string{key.Name}, key.Others...) {
			if value, inKeychain := values[name]; inKeychain && value != key.Value {
				kept = append(kept, render.Row{Cells: []string{name, projectList(wholeNames(key.Under[name]), 20)}, Tone: render.Info})
			}
		}
		row := &migrateRow{name: key.Name, key: &startup.Key{Name: key.Name, Value: key.Value}, policy: store.Hidden,
			projects: projectList(key.Projects, len(key.Projects)), from: projectList(wholeNames(key.Projects), 20)}
		policy, listed := index[key.Name]
		value, inKeychain := values[key.Name]
		row.seen = store.Seen{Value: value, Found: inKeychain}
		switch {
		case inKeychain && listed:
			continue // envctl keeps its own
		case !store.Fits(t.store.Service, key.Name, key.Value):
			for _, place := range found.Places(key.Value) {
				left = append(left, startup.Left{Name: key.Name, Place: place, Reason: "It is too long for your Keychain."})
			}
			continue
		case !listed && slices.Contains(unlisted, key.Name):
			left = append(left, startup.Left{Name: key.Name, Place: found.Places(key.Value)[0], Reason: "Your Keychain holds it, but envctl's list doesn't. Run: envctl doctor"})
			continue
		case listed:
			row.state, row.policy = migrateMissing, policy
		}
		if len(key.Others) > 0 {
			row.also = "Your files also call it " + someOf(key.Others) + "."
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
	for i, l := range left {
		offered := func(row *migrateRow) bool { return row.name == l.Name }
		_, listed := index[l.Name]
		switch {
		case l.Reason != projects.WhyUnsure || l.Name == "":
		case listed || slices.Contains(unlisted, l.Name): // envctl set would replace it
			left[i].Reason += " envctl already has a key named " + l.Name + "."
		case slices.ContainsFunc(rows, offered) || slices.ContainsFunc(others, offered):
			left[i].Reason += " The list below has a key named " + l.Name + "."
		default:
			left[i].Reason += " To save it yourself, run: envctl set " + l.Name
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

// projectList counts projects and names them, up to a number of names.
func projectList(names []string, most int) string {
	if len(names) == 1 {
		return names[0]
	}
	list := fmt.Sprintf("%d projects: %s", len(names), strings.Join(names[:min(len(names), most)], ", "))
	if len(names) > most {
		list += fmt.Sprintf(" and %d more", len(names)-most)
	}
	return list
}

// wholeNames keeps each name in one piece on a page.
func wholeNames(names []string) []string {
	out := make([]string, len(names))
	for i, name := range names {
		out[i] = render.Whole(name)
	}
	return out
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
	t.page.Text("Start a program with the saved key. In place of COMMAND, put the one command that starts it, such as npm start:")
	t.page.Detail("envctl run --only " + names[0] + " -- COMMAND")
	if found != nil {
		for _, key := range found.Keys {
			if key.Name == names[0] && len(key.Others) > 0 {
				t.page.Text("In a project that calls it " + key.Others[0] + ":")
				t.page.Detail("envctl run --only " + key.Others[0] + "=" + key.Name + " -- COMMAND")
			}
		}
	}
	t.page.Text("Then see if the program still needs the old line in its .env file. Put a # at the start of that line, which switches it off, and start the program with the saved key again, as shown above. If it works, delete the line. If it does not, take the # away. The program may read only its .env file, or expect the key under another name.")
	t.page.Message(render.Warn, "Until the line is gone, any program or agent that can read the file can read the key.")
}
