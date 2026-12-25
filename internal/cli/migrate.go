package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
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
}

func (r *migrateRow) keepsSaved() bool { return r.state == migrateDiffers && !r.useFile }

func (r *migrateRow) where() string {
	var places []string
	for _, p := range r.places {
		places = append(places, p.String())
	}
	return strings.Join(places, " and ")
}

func cmdMigrate(s *store.Store, args []string, stdout io.Writer, state renderState, noInteraction bool) error {
	undo := len(args) == 1 && args[0] == "--undo"
	if len(args) != 0 && !undo {
		return exit.New(exitUsage, "migrate accepts only --undo\n  envctl migrate --help")
	}
	if !migrateSupported {
		return exit.New(exitUsage, "migrate works on macOS only")
	}
	if noInteraction || !state.enabled || os.Getenv("TERM") == "dumb" || !terminalFile(os.Stdin) || !terminalWriter(stdout) {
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
	m := &migration{store: s, scan: scan, stdout: stdout, state: state, r: render.New(stdout, state.colour)}
	if undo {
		return m.undo()
	}
	return m.move()
}

type migration struct {
	store  *store.Store
	scan   *startup.Scan
	stdout io.Writer
	state  renderState
	r      render.Renderer
	copied bool
	failed bool
}

func (m *migration) finish() error {
	if m.failed {
		return childExitCode(exitSystem)
	}
	return nil
}

func (m *migration) stopped(reason string) error {
	m.r.Rule()
	m.r.Message(render.Info, reason+" Nothing was copied and no file was changed.", "")
	return childExitCode(exitUsage)
}

// saved reads what envctl holds for each row, from one moment.
func (m *migration) saved(names []string) (map[string]store.Policy, map[string]string, error) {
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

func (m *migration) move() error {
	opened, known := terminalOpened()
	if !known || m.scan.ChangedSince(opened) {
		// It still has the keys the files used to set, so it proves nothing about the files as they are.
		m.r.Header("migrate", "Move keys out of your startup files")
		m.r.Message(render.Info, "Your startup files changed after this terminal opened.", "")
		m.r.Line("    Open a new terminal window and run envctl migrate there. It checks the keys you moved,")
		m.r.Line("    and offers any that are left.")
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
			left = append(left, startup.Left{Name: key.Name, Place: key.Places[0], Reason: "Your Keychain holds it, but envctl's list doesn't. Run: envctl doctor"})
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

	m.r.Header("migrate", "Move keys out of your startup files")
	if len(rows) == 0 {
		m.r.Message(render.Info, "No keys to move in your zsh startup files.", "")
	} else {
		m.r.Message(render.Info, render.Counted(len(rows), "key", "keys")+" found. Your files stay as they are until you confirm twice.", "")
	}
	m.checkMoved(index, values)
	m.leftForYou(left)
	if len(rows)+len(others) == 0 {
		return nil
	}
	if time.Since(opened) > 10*time.Minute {
		// A file envctl can't see may have changed too.
		m.r.Rule()
		m.r.Message(render.Info, "This terminal has been open for a while.", "")
		m.r.Line("    If you changed a key in any file since then, press Q and run this in a new terminal window.")
	}
	m.r.Rule()
	p := &picker{title: "Choose what to move", rows: rows, others: others, scopes: true}
	err = p.run(m)
	chosen := p.chosen()
	if len(rows) == 0 && len(chosen) == 0 {
		return nil // There was no key to choose, so leaving is not a cancellation.
	}
	if err != nil {
		return m.stopped(err.Error())
	}
	if len(chosen) == 0 {
		return m.stopped("You ticked no keys.")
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
	m.r.Rule()
	m.r.Section("▤", "Keys you moved")
	for _, name := range gone {
		m.r.Message(render.Warn, name+" was moved, but your Keychain doesn't hold it now. Run: envctl doctor", "")
	}
	if len(moved) == 0 {
		return
	}
	loaded := 0
	for _, name := range moved {
		switch value, found := os.LookupEnv(name); {
		case !found:
			m.r.Message(render.Warn, name+" was moved, but this terminal doesn't have it.", "")
		case value != values[name]:
			m.r.Message(render.Warn, name+" was moved, but this terminal has a different value.", "")
		default:
			loaded++
		}
	}
	if loaded < len(moved) {
		m.r.Line("    If you changed the key a moment ago, look again in a new terminal. If not, something in your")
		m.r.Line("    startup files gets in the way. To put the line back, run: envctl migrate --undo")
	}
	if loaded == 0 {
		return
	}
	count := render.Counted(loaded, "moved key", "moved keys")
	if mayInherit() {
		m.r.Message(render.Info, count+" found, but they may have been passed on by the program this shell runs in.", "")
		m.r.Line("    To be sure, open a new window in your terminal app and run: envctl migrate")
		return
	}
	verb := " load"
	if loaded == 1 {
		verb = " loads"
	}
	m.r.Message(render.OK, count+verb+" in this terminal.", "")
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

func (m *migration) leftForYou(left []startup.Left) {
	if len(left) == 0 {
		return
	}
	m.r.Rule()
	m.r.Section("▤", fmt.Sprintf("Left for you (%d)", len(left)))
	for _, l := range left {
		where := l.Place.File.Shown
		if l.Place.Line > 0 {
			where = l.Place.String()
		}
		if l.Name != "" {
			where = l.Name + "   " + where
		}
		m.r.Line("  " + where)
		m.r.Line("    " + l.Reason)
	}
}

func (m *migration) copyThenRemove(chosen []*migrateRow) error {
	m.r.Rule()
	m.r.Section("▤", "Step 1 of 2: copy to your Keychain")
	copies := 0
	for _, row := range chosen {
		switch {
		case row.state == migrateSame:
			m.r.Message(render.Info, row.name, "already saved, "+scopeTitle(row.policy))
		case row.keepsSaved():
			m.r.Message(render.Info, row.name, "keep envctl's value")
		case row.state == migrateDiffers:
			copies++
			m.r.Message(render.Info, row.name, "replace envctl's value, "+scopeTitle(row.policy))
		default:
			copies++
			m.r.Message(render.Info, row.name, scopeTitle(row.policy))
		}
	}
	hold := holdSignals()
	defer hold.release()
	var ready []*migrateRow
	if copies > 0 {
		if err := m.confirm("Copy now? Your files stay as they are. [y/N] "); err != nil {
			return m.stopped(err.Error())
		}
		m.r.Rule()
	}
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
			m.r.Message(render.Warn, row.name+" was not copied, because you stopped envctl.", "")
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
			m.r.Message(render.Fail, row.name+" was not copied: "+strings.TrimPrefix(err.Error(), "envctl: ")+".", "")
			continue
		}
		m.r.Message(render.OK, row.name+" copied and checked.", scopeTitle(row.policy))
		m.copied = true
		ready = append(ready, row)
	}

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
	m.r.Rule()
	m.r.Section("▤", "Step 2 of 2: remove the old lines")
	for _, row := range ready {
		if !slices.ContainsFunc(kept, func(k startup.Kept) bool { return k.Key == row.key }) {
			m.r.Message(render.Info, row.name, row.where()+linkTargets(row.places))
		}
	}
	m.r.Line("    A note with the key's name takes each line's place, so undo knows where it goes.")
	if changes[0].AddHook {
		m.r.Message(render.Info, "Add to the end of "+changes[0].File.Shown+": "+startup.Hook, "")
		m.r.Line("    Every new terminal then loads all the Shell keys you have saved.")
	}
	for _, k := range append(slices.Clone(stays), kept...) {
		m.r.Message(render.Warn, k.Key.Name+" stays in the file. "+k.Reason, "")
	}
	if err := m.confirm("Remove these lines? [y/N] "); err != nil {
		for _, row := range ready {
			if !slices.ContainsFunc(kept, func(k startup.Kept) bool { return k.Key == row.key }) {
				stays = append(stays, startup.Kept{Key: row.key, Reason: "You kept it."})
			}
		}
		return m.result(nil, append(stays, kept...))
	}
	removed, more, err := m.remove(ready, hold)
	if err != nil {
		return m.removalFailed(err)
	}
	return m.result(removed, append(stays, more...))
}

func (m *migration) removalFailed(err error) error {
	return exit.New(exitSystem, "%s; no line was removed\n  Your keys are still in your files. Run again: envctl migrate", strings.TrimPrefix(err.Error(), "envctl: "))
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
			stays = append(stays, startup.Kept{Key: row.key, Reason: "Its scope changed while envctl was running."})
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
			problem = "You stopped envctl before it changed " + c.File.Shown + "."
		case noHook && slices.ContainsFunc(verified, func(row *migrateRow) bool { return row.policy != store.Hidden && slices.Contains(c.Names, row.name) }):
			problem = "envctl could not add its loading line to ~/.zshrc."
		default:
			if err := c.Apply(); err != nil {
				problem = "envctl did not change " + c.File.Shown + ": " + err.Error() + "."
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

func (m *migration) result(removed []*migrateRow, stays []startup.Kept) error {
	m.r.Rule()
	m.r.Section("✧", "Result")
	if len(removed) > 0 {
		m.r.Message(render.OK, render.Counted(len(removed), "key", "keys")+" moved. The old lines are gone.", "")
	}
	for _, k := range stays {
		places := k.Places
		if places == nil {
			places = k.Key.Places
		}
		m.r.Message(render.Warn, k.Key.Name+" is still in "+(&migrateRow{places: places}).where()+". "+k.Reason, "")
	}
	if len(stays) > 0 {
		m.r.Line("    Programs can still read it there. When you're ready, run: envctl migrate")
	}
	if len(removed) > 0 {
		m.r.Rule()
		if slices.ContainsFunc(removed, func(row *migrateRow) bool { return row.policy != store.Hidden }) {
			m.r.Line("  Now open a new terminal window and run envctl migrate again.")
			m.r.Line("  It checks that the keys load there. Then try your programs.")
		} else {
			m.r.Line("  Open a new terminal and try your programs.")
		}
		for _, row := range removed {
			if row.policy == store.Hidden {
				m.r.Line("  " + row.name + " no longer loads by itself. Name it when you need it:")
				m.r.Line("    envctl run --only " + row.name + " -- COMMAND")
			}
		}
		m.r.Line("  To put the lines back, run:")
		m.r.Line("    envctl migrate --undo")
	}
	m.r.Rule()
	m.r.Message(render.Warn, "These keys were in plain text. Copies may remain in backups or Git history.", "")
	m.r.Line("    To be safe, replace each one at the service that issued it.")
	if m.copied {
		mutationFreshnessResult(m.store, m.stdout, m.state, nil)
	}
	return m.finish()
}

func linkTargets(places []startup.Place) string {
	var targets []string
	for _, p := range places {
		if p.File.Target != "" && !slices.Contains(targets, p.File.Target) {
			targets = append(targets, p.File.Target)
		}
	}
	if len(targets) == 0 {
		return ""
	}
	return " (a link to " + strings.Join(targets, " and ") + ")"
}

func scopeTitle(policy store.Policy) string {
	if policy == store.Hidden {
		return "Command"
	}
	return "Shell"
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
			reason = "Another line may set it: " + at.String() + "."
		} else if note.Place.File.ReadOnly != "" {
			reason = "envctl does not change this file, because " + note.Place.File.ReadOnly + "."
		}
		if reason != "" {
			left = append(left, startup.Left{Name: note.Name, Place: note.Place, Reason: reason})
			continue
		}
		rows = append(rows, &migrateRow{name: note.Name, places: []startup.Place{note.Place}, note: &note, policy: policy})
	}
	m.r.Header("migrate", "Put keys back into your startup files")
	m.r.Message(render.Info, render.Counted(len(rows), "key", "keys")+" can go back where envctl found them.", "")
	m.leftForYou(left)
	if len(rows) == 0 {
		return nil
	}
	m.r.Rule()
	p := &picker{title: "Choose what to put back", rows: rows}
	if err := p.run(m); err != nil {
		return m.stopped(err.Error())
	}
	chosen := p.chosen()
	if len(chosen) == 0 {
		return m.stopped("You ticked no keys.")
	}
	m.r.Rule()
	m.r.Section("↻", "Confirmation")
	for _, row := range chosen {
		m.r.Message(render.Info, row.name, row.where()+linkTargets(row.places))
	}
	m.r.Message(render.Warn, "This writes the keys as plain text. Any program or agent that can read the file can read them.", "")
	hold := holdSignals()
	defer hold.release()
	if err := m.confirm("Write these keys back? [y/N] "); err != nil {
		return m.stopped(err.Error())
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
	m.r.Rule()
	m.r.Section("✧", "Result")
	for _, row := range chosen {
		value, err := m.store.GetLocked(row.name)
		policy, listed := index[row.name]
		if err != nil || !listed {
			m.failed = true
			m.r.Message(render.Fail, row.name+" was not put back. envctl does not hold it now.", "")
			continue
		}
		row.policy = policy
		restores = append(restores, startup.Restore{Note: *row.note, Value: value})
	}
	var back []string
	for _, c := range m.scan.PlanRestore(restores) {
		if hold.stopped() {
			m.failed = true
			m.r.Message(render.Warn, "You stopped envctl before it changed "+c.File.Shown+".", "")
			continue
		}
		if err := c.Apply(); err != nil {
			m.failed = true
			m.r.Message(render.Fail, "envctl did not change "+c.File.Shown+": "+err.Error()+".", "")
			continue
		}
		back = append(back, c.Names...)
	}
	slices.Sort(back)
	back = slices.Compact(back)
	if len(back) > 0 {
		m.r.Message(render.OK, render.Counted(len(back), "key", "keys")+" put back: "+strings.Join(back, ", ")+".", "")
		m.r.Line("    envctl still holds a copy.")
	}
	for i, row := range chosen {
		first := !slices.ContainsFunc(chosen[:i], func(earlier *migrateRow) bool { return earlier.name == row.name })
		if first && row.policy != store.Hidden && slices.Contains(back, row.name) {
			m.r.Message(render.Info, "envctl still loads "+row.name+" too, and its value wins if you change the line. To stop that, run:", "")
			m.r.Line("    envctl scope " + row.name + " command")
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
