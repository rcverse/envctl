package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/startup"
	"github.com/rcverse/envctl/internal/store"
	"golang.org/x/sys/unix"
)

var (
	migrateHome    = os.UserHomeDir
	migrateTimeout = 5 * time.Minute
	migrateManaged = chezmoiManages

	migrateSupported = runtime.GOOS == "darwin"
)

// chezmoiManages reports whether chezmoi could write the file again. Only its own "no" counts as no.
func chezmoiManages(path string) bool {
	bin, err := exec.LookPath("chezmoi")
	if err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "source-path", path)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if cmd.Run() == nil {
		return true
	}
	return !strings.Contains(stderr.String(), "not managed") && !strings.Contains(stderr.String(), "not in destination directory")
}

// whyUnlisted is why envctl leaves a name alone, where a save would replace a key it does not know.
const whyUnlisted = "Your Keychain has a key with this name that envctl does not list. Run: envctl doctor"

type migrateState int

const (
	migrateNew     migrateState = iota
	migrateSame                 // envctl holds this value
	migrateDiffers              // envctl holds another value
	migrateMissing              // envctl lists the name, and the Keychain has no value
)

type migrateRow struct {
	name    string
	places  []startup.Place
	key     *startup.Key  // when moving
	note    *startup.Note // when undoing
	state   migrateState
	policy  store.Policy
	ticked  bool
	useFile bool
	seen    store.Seen // what the Keychain held when the list was drawn

	// for scan, which finds a key in projects
	projects string
	from     string // the same, for the question, where nothing is cut short
	also     string // its other names
	clash    string // other values with its name
}

func (r *migrateRow) keepsSaved() bool { return r.state == migrateDiffers && !r.useFile }

func (r *migrateRow) where() string {
	if r.projects != "" {
		return r.projects
	}
	var places []string
	for _, p := range r.places {
		places = append(places, p.String())
	}
	return strings.Join(places, " and ")
}

// shown is where, for a page: a line may break between places and never inside one.
func (r *migrateRow) shown() string {
	var places []string
	for _, p := range r.places {
		places = append(places, render.Whole(p.String()))
	}
	return strings.Join(places, " and ") + linkTargets(r.places)
}

func cmdMigrate(s *store.Store, args []string, stdout io.Writer, state renderState, noInteraction bool) error {
	undo := len(args) == 1 && args[0] == "--undo"
	if len(args) != 0 && !undo {
		return exit.New(exitUsage, "migrate accepts only --undo\n  envctl migrate --help")
	}
	if !migrateSupported {
		return exit.New(exitUsage, "migrate works on macOS only")
	}
	if !choosingScreen(stdout, state, noInteraction) {
		return exit.New(exitUsage, "migrate is a screen for you to use in your own terminal\n  Open one and run: envctl migrate")
	}
	home, err := migrateHome()
	if err != nil || home == "" {
		return exit.New(exitSystem, "cannot resolve the home folder")
	}
	scan, err := startup.Read(startup.Options{Home: home, ZDotDir: os.Getenv("ZDOTDIR"), Managed: migrateManaged})
	if err != nil {
		return exit.New(exitUsage, "%v; nothing was copied and no file was changed", err)
	}
	m := &migration{keyTask: keyTask{store: s, stdout: stdout, state: state, page: state.page}, scan: scan, undoing: undo}
	if undo {
		return m.undo()
	}
	return m.move()
}

// choosingScreen reports whether a person can choose keys here: in a terminal that can draw, and not through an agent's
// pipe.
func choosingScreen(stdout io.Writer, state renderState, noInteraction bool) bool {
	return !noInteraction && state.enabled && os.Getenv("TERM") != "dumb" && terminalFile(os.Stdin) && terminalWriter(stdout)
}

// keyTask is one run that brings keys from files into the Keychain: migrate, or scan.
type keyTask struct {
	store  *store.Store
	stdout io.Writer
	state  renderState
	page   render.Page
	copied bool
	failed bool
}

type migration struct {
	keyTask
	scan    *startup.Scan
	undoing bool
}

func (m *keyTask) finish() error {
	if m.failed {
		return childExitCode(exitSystem)
	}
	return nil
}

var errNothingTicked = errors.New("You ticked no keys.")

// stopped ends a run that changed nothing.
func (m *migration) stopped(reason error) error {
	left := " Nothing was copied and no file was changed."
	if m.undoing {
		left = " No file was changed."
	}
	m.page.Message(stopKind(reason), reason.Error()+left)
	return childExitCode(exitUsage)
}

// stopKind marks a limit as a failure, and a person's own no as none.
func stopKind(reason error) render.MessageKind {
	if errors.Is(reason, errMenuTimedOut) {
		return render.Fail
	}
	return render.Info
}

// saved reads what envctl holds under these names, or under every name of its list, from one moment.
func (m *keyTask) saved(names []string) (map[string]store.Policy, map[string]string, error) {
	lock, err := m.store.LockIndex(syscall.LOCK_SH)
	if err != nil {
		return nil, nil, err
	}
	defer lock.Close()
	index, err := m.store.ReadIndex()
	if err != nil {
		return nil, nil, err
	}
	values := map[string]string{}
	if names == nil {
		names = slices.Collect(maps.Keys(index))
	}
	for _, name := range names {
		value, err := m.store.GetLocked(name)
		if err == nil {
			values[name] = value
		} else if !errors.Is(err, store.ErrNotFound) {
			return nil, nil, err
		}
	}
	return index, values, nil
}

const moveTitle = "Move keys out of your startup files"

// movedGets needs no word about the loading line, because migrate adds it.
const movedGets = "every program and agent in a new terminal gets it, and so does every program started with envctl run alone"

func (m *migration) move() error {
	opened, known := terminalOpened()
	if !known || m.scan.ChangedSince(opened) {
		// It still has the keys the files used to set, so it proves nothing about the files as they are.
		m.page.Title("migrate", moveTitle)
		m.page.Message(render.Info, "Your startup files changed after this terminal opened.",
			"Open a new terminal window, to check the keys you moved or move more. There, run:", "envctl migrate")
		return childExitCode(exitUsage)
	}
	var names []string
	for _, key := range m.scan.Keys {
		names = append(names, key.Name)
	}
	for _, note := range m.scan.Notes {
		names = append(names, note.Name)
	}
	index, values, err := m.saved(names)
	if err != nil {
		return err
	}
	left := slices.Clone(m.scan.Left)
	// Reading a key takes a moment, so names outside the list are read only when they matter.
	saved := func(name string) string {
		if index[name] != store.Export {
			return ""
		}
		if _, held := values[name]; !held {
			values[name], _ = m.store.Get(name)
		}
		return values[name]
	}
	var rows, others []*migrateRow
	for _, key := range m.scan.Keys {
		// This comes before copying: an existing loading line would load an old value at once.
		if reason := m.scan.Disagrees(key, os.Environ(), saved); reason != "" {
			if key.Likely {
				left = append(left, startup.Left{Name: key.Name, Place: key.Places[0], Reason: reason})
			}
			continue
		}
		row := &migrateRow{name: key.Name, places: key.Places, key: key, policy: store.Export, ticked: key.Likely && !key.Elsewhere}
		policy, listed := index[key.Name]
		value, held := values[key.Name]
		row.seen = store.Seen{Value: value, Found: held}
		switch {
		case held && !listed:
			left = append(left, startup.Left{Name: key.Name, Place: key.Places[0], Reason: whyUnlisted})
			continue
		case held && value == key.Value:
			row.state, row.policy = migrateSame, policy
		case held:
			row.state, row.policy = migrateDiffers, policy
		case listed:
			row.state, row.policy = migrateMissing, policy
		}
		if key.Likely {
			rows = append(rows, row)
		} else {
			others = append(others, row)
		}
	}

	m.page.Title("migrate", moveTitle)
	if len(rows) == 0 {
		m.page.Message(render.Info, "No keys to move in your zsh startup files.")
	} else {
		m.page.Message(render.Info, render.Counted(len(rows), "key", "keys")+" found. Your files stay as they are until you confirm twice.")
	}
	if len(rows)+len(others) > 0 && time.Since(opened) > 10*time.Minute {
		// A file envctl can't see may have changed too.
		m.page.Message(render.Info, "This terminal has been open for a while.",
			"If you changed a key in any file since then, press Q and run this in a new terminal window.")
	}
	m.checkMoved(index, values)
	m.leftForYou(left)
	if len(rows)+len(others) == 0 {
		return nil
	}
	p := &picker{title: "Choose what to move", rows: rows, others: others, scopes: true, shell: movedGets, more: func(n int) string {
		return render.Counted(n, "variable that is probably not a key.", "variables that are probably not keys.")
	}, only: func(n int) string {
		return render.Counted(n, "variable is probably not a key.", "variables are probably not keys.")
	}}
	err = p.run(&m.keyTask)
	chosen := p.chosen()
	if len(rows) == 0 && len(chosen) == 0 {
		return nil // There was no key to choose, so leaving is not a cancellation.
	}
	if err != nil {
		return m.stopped(err)
	}
	if len(chosen) == 0 {
		return m.stopped(errNothingTicked)
	}
	return m.copyThenRemove(chosen)
}

// checkMoved says whether the Shell keys moved earlier load in this terminal.
func (m *migration) checkMoved(index map[string]store.Policy, values map[string]string) {
	var moved, gone []string
	for _, note := range m.scan.Notes {
		if index[note.Name] != store.Export || slices.Contains(moved, note.Name) || slices.Contains(gone, note.Name) {
			continue
		}
		if _, held := values[note.Name]; held {
			moved = append(moved, note.Name)
		} else {
			gone = append(gone, note.Name)
		}
	}
	if len(moved)+len(gone) == 0 {
		return
	}
	m.page.Heading("▤", "Keys you moved", "")
	for _, name := range gone {
		m.page.Message(render.Warn, "You moved "+name+", but your Keychain does not have it now. Run: envctl doctor")
	}
	if len(moved) == 0 {
		return
	}
	loaded := 0
	for _, name := range moved {
		switch value, found := os.LookupEnv(name); {
		case !found:
			m.page.Message(render.Warn, "You moved "+name+", but this terminal does not have it.")
		case value != values[name]:
			m.page.Message(render.Warn, "You moved "+name+", but this terminal has a different value.")
		default:
			loaded++
		}
	}
	if loaded < len(moved) {
		m.page.Detail("If you changed the key a moment ago, look again in a new terminal. If not, something in your startup files gets in the way. To put the line back, run: envctl migrate --undo")
	}
	if loaded == 0 {
		return
	}
	count := render.Counted(loaded, "moved key", "moved keys")
	if mayInherit() {
		m.page.Message(render.Info, count+" found, but they may have been passed on by the program this shell runs in.",
			"To be sure, open a new window in your terminal app and run: envctl migrate")
		return
	}
	verb := " load"
	if loaded == 1 {
		verb = " loads"
	}
	m.page.Message(render.OK, count+verb+" in this terminal.")
}

// mayInherit reports whether this shell was started by something that had the keys already: another
// shell, tmux, screen or an editor. zsh counts the shells above it in SHLVL.
func mayInherit() bool {
	level, err := strconv.Atoi(os.Getenv("SHLVL"))
	return err != nil || level > 1 || os.Getenv("TMUX") != "" || os.Getenv("STY") != "" ||
		os.Getenv("TERM_PROGRAM") == "vscode" || os.Getenv("TERM_PROGRAM") == "zed" || os.Getenv("TERMINAL_EMULATOR") != ""
}

// terminalOpened is the time this terminal session's first process started, to the second below. ps
// answers in UTC, because it and Go read some time zone names differently.
var terminalOpened = func() (time.Time, bool) {
	leader, err := unix.Getsid(0)
	if err != nil {
		return time.Time{}, false
	}
	cmd := exec.Command("/bin/ps", "-o", "lstart=", "-p", strconv.Itoa(leader))
	cmd.Env = []string{"LC_ALL=C", "TZ=UTC0"}
	out, err := cmd.Output()
	if err != nil {
		return time.Time{}, false
	}
	opened, err := time.Parse(time.ANSIC, strings.TrimSpace(string(out)))
	return opened, err == nil
}

func (m *keyTask) leftForYou(left []startup.Left) {
	if len(left) == 0 {
		return
	}
	m.page.Heading("▤", fmt.Sprintf("Check these yourself (%d)", len(left)), "")
	var rows []render.Row
	for _, l := range left {
		where := l.Place.File.Shown
		if l.Place.Line > 0 {
			where = l.Place.String()
		}
		cells := []string{render.Whole(where)}
		if l.Name != "" {
			cells = []string{l.Name, render.Whole(where)}
		}
		rows = append(rows, render.Row{Cells: cells, More: []string{l.Reason}})
	}
	m.page.Rows(rows...)
}

func (m *migration) copyThenRemove(chosen []*migrateRow) error {
	m.page.Heading("▤", "Step 1 of 2: copy to your Keychain", "")
	copies := 0
	var rows []render.Row
	for _, row := range chosen {
		cells, tone := []string{row.name, scopeName(row.policy)}, render.Bare
		switch {
		case row.state == migrateSame:
			cells, tone = append(cells, "is already saved"), render.Info
		case row.keepsSaved():
			cells, tone = append(cells, "stays as envctl has it"), render.Info
		case row.state == migrateDiffers:
			copies++
			cells, tone = append(cells, "will replace envctl's value"), render.Warn
		default:
			copies++
		}
		rows = append(rows, render.Row{Cells: cells, Tone: tone})
	}
	m.page.Rows(rows...)
	hold := holdSignals()
	defer hold.release()
	if copies > 0 {
		if err := m.confirm("Copy now? Your files stay as they are."); err != nil {
			return m.stopped(err)
		}
	}
	ready := m.save(chosen, "copied", hold)

	var stays []startup.Kept
	for _, row := range chosen {
		if row.keepsSaved() {
			stays = append(stays, startup.Kept{Key: row.key, Reason: "envctl holds a different value."})
		} else if !slices.Contains(ready, row) {
			stays = append(stays, startup.Kept{Key: row.key, Reason: "It was not copied."})
		}
	}
	changes, kept, err := m.scan.PlanRemoval(moves(ready), envctlOnPath())
	if err != nil {
		return m.removalFailed(err)
	}
	if len(changes) == 0 || hold.stopped() {
		return m.result(nil, append(stays, kept...))
	}
	m.page.Heading("▤", "Step 2 of 2: remove the old lines", "")
	rows = nil
	var going []*migrateRow
	for _, row := range ready {
		if !slices.ContainsFunc(kept, func(k startup.Kept) bool { return k.Key == row.key }) {
			going = append(going, row)
			rows = append(rows, render.Row{Cells: []string{row.name, row.shown()}, Tone: render.Info})
		}
	}
	m.page.Rows(rows...)
	m.page.Message(render.Info, "envctl puts a note in each line's place, so that it can put the line back, with the key from your Keychain, if you ask: envctl migrate --undo")
	if changes[0].AddHook {
		m.page.Message(render.Info, "This line goes at the end of "+render.Whole(changes[0].File.Shown)+", so new terminals load your Shell keys:", startup.Hook)
	}
	for _, k := range append(slices.Clone(stays), kept...) {
		m.page.Message(render.Warn, k.Key.Name+" stays in the file. "+k.Reason)
	}
	if err := m.confirm("Remove these lines?"); err != nil {
		return m.keptLines(err, going)
	}
	removed, more, err := m.remove(ready, hold)
	if err != nil {
		return m.removalFailed(err)
	}
	return m.result(removed, append(stays, more...))
}

// save puts the chosen keys into the Keychain one by one, and checks each saved copy. It returns those that envctl holds
// with the file's value. done says on the screen what happened to a key.
func (m *keyTask) save(chosen []*migrateRow, done string, hold *heldSignals) (ready []*migrateRow) {
	names := make([]render.Row, len(chosen))
	for i, row := range chosen {
		names[i] = render.Row{Cells: []string{row.name, ""}}
	}
	copied := m.page.Columns(names...)
	for _, row := range chosen {
		if row.keepsSaved() {
			continue
		}
		if row.state == migrateSame {
			ready = append(ready, row)
			continue
		}
		if hold.stopped() {
			m.failed = true
			copied.Row(render.Row{Kind: render.Warn, Cells: []string{row.name, "not " + done + ", because you stopped envctl"}})
			continue
		}
		var err error
		if row.state == migrateNew {
			_, err = m.store.SetWithPolicy(row.name, row.key.Value, row.policy)
		} else {
			_, err = m.store.ReplaceSeen(row.name, row.key.Value, row.policy, row.seen)
		}
		if err != nil {
			m.failed = true
			copied.Row(render.Row{Kind: render.Fail, Cells: []string{row.name, "not " + done}, More: strings.Split(sentence(err), "\n")})
			continue
		}
		copied.Row(render.Row{Kind: render.OK, Cells: []string{row.name, done + " and checked"}, Tone: render.Info})
		m.copied = true
		ready = append(ready, row)
	}
	return ready
}

func (m *migration) removalFailed(err error) error {
	return exit.New(exitSystem, "%s; no line was removed\n  Your keys are still in your files. Run again: envctl migrate", exit.Inner{Err: err})
}

func moves(rows []*migrateRow) []startup.Move {
	var out []startup.Move
	for _, row := range rows {
		out = append(out, startup.Move{Key: row.key, Shell: row.policy != store.Hidden})
	}
	return out
}

func envctlOnPath() bool {
	_, err := exec.LookPath("envctl")
	return err == nil
}

// remove holds envctl's lock while it compares each value with the Keychain and changes the files, so
// no other envctl command can change a value between the two.
func (m *migration) remove(ready []*migrateRow, hold *heldSignals) (removed []*migrateRow, stays []startup.Kept, err error) {
	lock, err := m.store.LockIndex(syscall.LOCK_EX)
	if err != nil {
		return nil, nil, err
	}
	defer lock.Close()
	index, err := m.store.ReadIndex()
	if err != nil {
		return nil, nil, err
	}
	var verified []*migrateRow
	for _, row := range ready {
		value, err := m.store.GetLocked(row.name)
		policy, listed := index[row.name]
		if err != nil || !listed || value != row.key.Value {
			m.failed = true
			stays = append(stays, startup.Kept{Key: row.key, Reason: "Your Keychain does not hold its value now."})
			continue
		}
		if policy != row.policy {
			// The user agreed to a plan for the old scope, which may not have shown the loading line.
			m.failed = true
			stays = append(stays, startup.Kept{Key: row.key, Reason: "It changed between Shell and Command while envctl was running."})
			continue
		}
		verified = append(verified, row)
	}
	changes, kept, err := m.scan.PlanRemoval(moves(verified), envctlOnPath())
	if err != nil {
		return nil, nil, err
	}
	stays = append(stays, kept...)
	trouble := map[string]startup.Kept{}
	noHook := false
	for _, c := range changes {
		var problem string
		switch {
		case hold.stopped():
			problem = "You stopped envctl before it changed " + render.Whole(c.File.Shown) + "."
		case noHook && slices.ContainsFunc(verified, func(row *migrateRow) bool { return row.policy != store.Hidden && slices.Contains(c.Names, row.name) }):
			problem = "envctl could not add its loading line to ~/.zshrc."
		default:
			if err := c.Apply(); err != nil {
				problem = "envctl did not change " + render.Whole(c.File.Shown) + ": " + err.Error() + "."
			}
		}
		if problem == "" {
			continue
		}
		m.failed = true
		noHook = noHook || c.AddHook
		for _, row := range verified {
			for _, place := range row.places {
				if place.File == c.File {
					k := trouble[row.name]
					trouble[row.name] = startup.Kept{Key: row.key, Reason: problem, Places: append(k.Places, place)}
				}
			}
		}
	}
	for _, row := range verified {
		if k := trouble[row.name]; k.Key != nil {
			stays = append(stays, k)
		} else if !slices.ContainsFunc(kept, func(k startup.Kept) bool { return k.Key == row.key }) {
			removed = append(removed, row)
		}
	}
	return removed, stays, nil
}

// keptLines ends a run whose keys were copied and whose lines the user chose to keep.
func (m *migration) keptLines(reason error, going []*migrateRow) error {
	held, them, keys := "the key", "it", "key"
	if len(going) > 1 {
		held, them, keys = fmt.Sprintf("the %d keys", len(going)), "them", "keys"
	}
	if !slices.ContainsFunc(going, func(row *migrateRow) bool { return row.state == migrateSame }) {
		held += " you copied"
	}
	m.page.Message(stopKind(reason), reason.Error()+" Your files are unchanged. envctl also holds "+held+".",
		"Programs can still read "+them+" in your files. When you're ready to move the "+keys+": envctl migrate")
	return m.inPlainText()
}

func (m *migration) result(removed []*migrateRow, stays []startup.Kept) error {
	if len(removed) > 0 {
		m.page.Message(render.OK, render.Counted(len(removed), "key", "keys")+" moved. The old lines are gone.")
	}
	for _, k := range stays {
		places := k.Places
		if places == nil {
			places = k.Key.Places
		}
		m.page.Message(render.Warn, k.Key.Name+" is still in "+(&migrateRow{places: places}).shown()+". "+k.Reason)
	}
	if len(stays) > 0 {
		m.page.Detail("Programs can still read it there. When you're ready, run: envctl migrate")
	}
	if len(removed) > 0 {
		m.page.Heading("→", "Next", "")
		if slices.ContainsFunc(removed, func(row *migrateRow) bool { return row.policy != store.Hidden }) {
			m.page.Text("Open a new terminal window and run this there. It says whether the keys you moved load:")
			m.page.Detail("envctl migrate")
		} else {
			m.page.Text("Open a new terminal and try your programs.")
		}
		for _, row := range removed {
			if row.policy == store.Hidden {
				m.page.Text(row.name + " no longer loads by itself. Name it when you need it:")
				m.page.Detail("envctl run --only " + row.name + " -- COMMAND")
			}
		}
		m.page.Text("To put the old lines back:")
		m.page.Detail("envctl migrate --undo")
	}
	return m.inPlainText()
}

// inPlainText is the last word on keys that a file held, whether or not their lines are gone.
func (m *migration) inPlainText() error {
	m.page.Message(render.Warn, "These keys were in plain text. Copies may remain in backups or Git history.",
		"To be safe, replace each one at the service that issued it.")
	if m.copied {
		mutationFreshnessResult(m.store, m.stdout, m.state, nil)
	}
	return m.finish()
}

func linkTargets(places []startup.Place) string {
	var targets []string
	for _, p := range places {
		if p.File.Target != "" && !slices.Contains(targets, render.Whole(p.File.Target)) {
			targets = append(targets, render.Whole(p.File.Target))
		}
	}
	if len(targets) == 0 {
		return ""
	}
	return " (a link to " + strings.Join(targets, " and ") + ")"
}

func (m *migration) undo() error {
	var names []string
	for _, note := range m.scan.Notes {
		names = append(names, note.Name)
	}
	index, values, err := m.saved(names)
	if err != nil {
		return err
	}
	var rows []*migrateRow
	var left []startup.Left
	for _, note := range m.scan.Notes {
		reason := ""
		_, held := values[note.Name]
		policy, listed := index[note.Name]
		if !held || !listed {
			reason = "envctl no longer holds this key."
		} else if at, set := m.scan.SetAt(note.Name); set {
			reason = "Another line may set it: " + render.Whole(at.String()) + "."
		} else if note.Place.File.ReadOnly != "" {
			reason = "envctl does not change this file, because " + note.Place.File.ReadOnly + "."
		}
		if reason != "" {
			left = append(left, startup.Left{Name: note.Name, Place: note.Place, Reason: reason})
			continue
		}
		rows = append(rows, &migrateRow{name: note.Name, places: []startup.Place{note.Place}, note: &note, policy: policy})
	}
	m.page.Title("migrate", "Put keys back into your startup files")
	switch {
	case len(rows) > 0:
		m.page.Message(render.Info, render.Counted(len(rows), "key", "keys")+" can go back where envctl found them.")
	case len(left) > 0:
		m.page.Message(render.Info, "No keys can go back.")
	default:
		m.page.Message(render.Info, "Nothing to put back. envctl has moved no keys out of these files.")
	}
	m.leftForYou(left)
	if len(rows) == 0 {
		return nil
	}
	p := &picker{title: "Choose what to put back", rows: rows}
	if err := p.run(&m.keyTask); err != nil {
		return m.stopped(err)
	}
	chosen := p.chosen()
	if len(chosen) == 0 {
		return m.stopped(errNothingTicked)
	}
	m.page.Heading("▤", "What goes back", "")
	var lines []render.Row
	for _, row := range chosen {
		lines = append(lines, render.Row{Cells: []string{row.name, row.shown()}, Tone: render.Info})
	}
	m.page.Rows(lines...)
	m.page.Message(render.Warn, "This writes the keys as plain text. Any program or agent that can read the file can read them.")
	hold := holdSignals()
	defer hold.release()
	if err := m.confirm("Write these keys back?"); err != nil {
		return m.stopped(err)
	}
	lock, err := m.store.LockIndex(syscall.LOCK_EX)
	if err != nil {
		return err
	}
	defer lock.Close()
	index, err = m.store.ReadIndex()
	if err != nil {
		return err
	}
	var restores []startup.Restore
	for _, row := range chosen {
		value, err := m.store.GetLocked(row.name)
		policy, listed := index[row.name]
		if err != nil || !listed {
			m.failed = true
			m.page.Message(render.Fail, row.name+" was not put back. envctl does not hold it now.")
			continue
		}
		row.policy = policy
		restores = append(restores, startup.Restore{Note: *row.note, Value: value})
	}
	var back []string
	for _, c := range m.scan.PlanRestore(restores) {
		if hold.stopped() {
			m.failed = true
			m.page.Message(render.Warn, "You stopped envctl before it changed "+render.Whole(c.File.Shown)+".")
			continue
		}
		if err := c.Apply(); err != nil {
			m.failed = true
			m.page.Message(render.Fail, "envctl did not change "+render.Whole(c.File.Shown)+": "+err.Error()+".")
			continue
		}
		back = append(back, c.Names...)
	}
	slices.Sort(back)
	back = slices.Compact(back)
	if len(back) > 0 {
		m.page.Message(render.OK, render.Counted(len(back), "key", "keys")+" put back.", "envctl still holds a copy.")
	}
	for i, row := range chosen {
		first := !slices.ContainsFunc(chosen[:i], func(earlier *migrateRow) bool { return earlier.name == row.name })
		if first && row.policy != store.Hidden && slices.Contains(back, row.name) {
			m.page.Message(render.Info, "envctl still loads "+row.name+" too, and its value wins if you change the line. To stop that, run:", "envctl scope "+row.name+" command")
		}
	}
	return m.finish()
}

// heldSignals keeps Ctrl-C and a closing window from ending envctl halfway through a key or a file.
type heldSignals struct {
	signals chan os.Signal
	seen    bool
}

func holdSignals() *heldSignals {
	h := &heldSignals{signals: make(chan os.Signal, 1)}
	signal.Notify(h.signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	return h
}

func (h *heldSignals) stopped() bool {
	select {
	case <-h.signals:
		h.seen = true
	default:
	}
	return h.seen
}

func (h *heldSignals) release() { signal.Stop(h.signals) }
