package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

type menuKey int

const (
	keyOther menuKey = iota
	keyUp
	keyDown
	keyEnter
	keyQuit
)

var (
	errMenuStopped  = errors.New("Cancelled.")
	errMenuTimedOut = errors.New("Time ran out.")
)

// readMenu drops anything typed early, shows the screen, then hands typed keys to handle until it
// reports that it is done. The terminal is back in its normal mode whenever readMenu returns, a signal
// included.
func readMenu(stdin *os.File, timeout time.Duration, show func(), handle func(key menuKey, char byte) (done bool)) error {
	return readKeys(stdin, timeout, "qQ", show, handle)
}

// readKeys is readMenu with the letters that quit.
func readKeys(stdin *os.File, timeout time.Duration, quits string, show func(), handle func(key menuKey, char byte) (done bool)) (result error) {
	fd := int(stdin.Fd())
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	defer signal.Stop(interrupted)
	old, err := term.MakeRaw(fd)
	if err != nil {
		return errMenuStopped
	}
	defer term.Restore(fd, old)
	discardTerminalInput(fd)
	show()
	deadline := time.Now().Add(timeout)
	one := make([]byte, 1)
	next := func(wait time.Time) (byte, bool, error) {
		for {
			select {
			case <-interrupted:
				return 0, false, errMenuStopped
			default:
			}
			// Non-blocking reads would make writes to the same terminal give up when it is slow.
			var ready unix.FdSet
			ready.Set(fd)
			pause := unix.NsecToTimeval(int64(5 * time.Millisecond))
			n, err := unix.Select(fd+1, &ready, nil, nil, &pause)
			if n > 0 {
				n, err = unix.Read(fd, one)
				if n == 1 {
					return one[0], true, nil
				}
				if err == nil {
					return 0, false, errMenuStopped
				}
			}
			if err != nil && err != unix.EINTR && err != unix.EAGAIN {
				return 0, false, errMenuStopped
			}
			if time.Now().After(wait) {
				return 0, false, nil
			}
		}
	}
	for {
		char, got, err := next(deadline)
		if err != nil {
			return err
		}
		if !got {
			return errMenuTimedOut
		}
		key := keyOther
		switch char {
		case '\r', '\n':
			key = keyEnter
		case 0x03, 0x04:
			key = keyQuit
		case 0x1b:
			// An arrow arrives as Escape, a bracket or O, and a final letter. Escape alone quits.
			soon := time.Now().Add(100 * time.Millisecond)
			lead, more, err := next(soon)
			if err != nil {
				return err
			}
			if !more {
				key = keyQuit
				break
			}
			if lead != '[' && lead != 'O' {
				continue
			}
			for more {
				if char, more, err = next(soon); err != nil {
					return err
				}
				if char >= '@' && char <= '~' {
					break
				}
			}
			switch char {
			case 'A':
				key = keyUp
			case 'B':
				key = keyDown
			default:
				if lineWaiting(fd) {
					dropPaste(fd, 50*time.Millisecond) // an answer does not come with codes before it
				}
				continue
			}
		}
		if key == keyOther && strings.IndexByte(quits, char) >= 0 && lineWaiting(fd) {
			dropPaste(fd, 50*time.Millisecond) // more at once is a paste, not an answer
			continue
		}
		if key == keyQuit || strings.IndexByte(quits, char) >= 0 && key == keyOther {
			return errMenuStopped
		}
		if handle(key, char) {
			return nil
		}
	}
}

// confirm asks a yes-or-no question where anything but a y by itself means no. A key that is still held down from the last
// answer has to come up first.
func (m *keyTask) confirm(question string) error {
	yes := false
	fd := int(os.Stdin.Fd())
	err := readMenu(os.Stdin, migrateTimeout, func() {
		dropPaste(fd, 150*time.Millisecond)
		m.page.On(rawLines{m.stdout}).Question(question)
	}, func(key menuKey, char byte) bool {
		yes = key == keyOther && (char == 'y' || char == 'Y')
		if waits(fd, 50*time.Millisecond) { // more at once is a paste, not an answer
			yes = false
			dropPaste(fd, 50*time.Millisecond)
		}
		return true
	})
	if err == nil && !yes {
		err = errMenuStopped
	}
	switch err {
	case nil:
		m.page.Answer("y")
	case errMenuStopped:
		m.page.Answer("n")
	}
	return err
}

func windowSize(stdout io.Writer) (width, height int) {
	if file, ok := stdout.(*os.File); ok {
		if w, h, err := term.GetSize(int(file.Fd())); err == nil && w > 0 && h > 0 {
			return w, h
		}
	}
	return 80, 24
}

// shellGets is true once ~/.zshrc has the loading line, which migrate adds.
const shellGets = "every program and agent in a new terminal gets it"

type picker struct {
	title  string
	rows   []*migrateRow
	others []*migrateRow // shown on request
	scopes bool          // moving, so scope and value can be chosen
	shell  string        // who gets a Shell key, beside the scopes
	single bool          // of the rows with one name, at most one can be ticked

	more, only func(n int) string // what the others are: beside rows, and with no rows

	at, height int
}

func (p *picker) chosen() []*migrateRow {
	var out []*migrateRow
	for _, row := range p.rows {
		if row.ticked {
			out = append(out, row)
		}
	}
	return out
}

func (p *picker) run(m *keyTask) error {
	return readMenu(os.Stdin, migrateTimeout, func() { m.page.On(rawLines{m.stdout}).Menu(); p.draw(m) }, func(key menuKey, char byte) bool {
		var row *migrateRow
		if len(p.rows) > 0 {
			row = p.rows[p.at]
		}
		switch {
		case key == keyEnter:
			return true
		case key == keyUp && row != nil:
			p.at = (p.at + len(p.rows) - 1) % len(p.rows)
		case key == keyDown && row != nil:
			p.at = (p.at + 1) % len(p.rows)
		case char == ' ' && row != nil:
			row.ticked = !row.ticked
			for _, twin := range p.rows {
				if p.single && row.ticked && twin != row && twin.name == row.name {
					twin.ticked = false
				}
			}
		case (char == 's' || char == 'S') && p.scopes && row != nil && row.ticked && row.state == migrateNew:
			if row.policy == store.Hidden {
				row.policy = store.Export
			} else {
				row.policy = store.Hidden
			}
		case (char == 'u' || char == 'U') && row != nil && row.state == migrateDiffers:
			row.useFile = !row.useFile
		case (char == 'a' || char == 'A') && len(p.others) > 0:
			p.rows, p.others = append(p.rows, p.others...), nil
		default:
			return false
		}
		p.draw(m)
		return false
	})
}

func (r *migrateRow) hint() string {
	switch {
	case r.state == migrateDiffers && r.useFile:
		return "Replaces the different value envctl holds. Press U to keep envctl's."
	case r.state == migrateDiffers:
		return "envctl holds a different value and keeps it. Press U to use this one."
	case r.key != nil && r.key.Elsewhere:
		return "Some programs read this file but not ~/.zshrc. They would lose the key."
	}
	return r.clash
}

// draw replaces the previous drawing. No line is wider than the window and rows scroll within it, because
// moving the cursor up only works for lines that are still on the screen.
func (p *picker) draw(m *keyTask) {
	width, height := windowSize(m.stdout)
	nameWidth := 0
	for _, row := range p.rows {
		nameWidth = max(nameWidth, len(row.name))
	}
	nameWidth = min(nameWidth, max(12, width/2-8))
	keys := "↑↓ Go   Space Tick   Enter Next   Q Quit"
	var foot []string
	if p.scopes {
		keys = "↑↓ Go   Space Tick   S Who gets it   Enter Next   Q Quit"
		foot = append(foot, "")
		for _, scope := range [][2]string{
			{"  ◆ Shell     ", p.shell},
			{"  ◇ Command   ", "only a program started with envctl run --only NAME gets it"},
		} {
			lead := scope[0]
			for _, line := range render.Wrap(scope[1], width-1-render.Width(lead)) {
				foot = append(foot, lead+line)
				lead = strings.Repeat(" ", render.Width(lead))
			}
		}
	}
	title := p.title
	if len(p.rows) == 0 {
		title, keys = "Look further", "A Show   Q Quit"
		foot = []string{"  " + p.only(len(p.others))}
	} else if len(p.others) > 0 {
		more := "Press A to show " + p.more(len(p.others))
		for _, line := range render.Wrap(more, width-3) {
			foot = append(foot, "  "+line)
		}
	}
	heading := func(title string) []string {
		return m.page.HeadingLines("◇", fit(title, width-3), keys, width-1)
	}
	room := max(1, height-len(heading(title+" (10 to 20 of 20)"))-len(foot)-2)

	var blocks [][]string
	for i, row := range p.rows {
		pointer, tick, scope := "  ", "[ ]", ""
		if i == p.at {
			pointer = "> "
		}
		if row.ticked {
			tick = "[x]"
		}
		if p.scopes && (row.ticked || row.state != migrateNew) {
			scope = scopeName(row.policy)
		}
		text := fmt.Sprintf("  %s%s %-*s   ", pointer, tick, nameWidth, fit(row.name, nameWidth))
		if p.scopes {
			text += fmt.Sprintf("%-9s   ", scope)
		}
		lines, under := []string{text + row.where()}, []string{}
		if render.Width(lines[0]) >= width {
			lines[0], under = strings.TrimRight(text, " "), append(under, "    "+row.where())
		}
		paint := func(line string) string { return fit(line, width-1) }
		if i == p.at {
			paint = func(line string) string { return m.page.Current(fit(line, width-1)) }
		}
		block := []string{paint(lines[0])}
		for _, line := range under {
			block = append(block, paint(line))
		}
		for _, note := range []struct {
			text string
			tone render.MessageKind
		}{{row.also, render.Info}, {row.hint(), render.Warn}} {
			for _, line := range render.Wrap(note.text, width-5) {
				if line != "" {
					block = append(block, "    "+m.page.Toned(note.tone, fit(line, width-5)))
				}
			}
		}
		blocks = append(blocks, block)
	}
	// Show the chosen row and as many neighbours as fit.
	first, last := around(blocks, p.at, room)
	var out strings.Builder
	if p.height > 0 {
		fmt.Fprintf(&out, "\r\x1b[%dA\x1b[J", p.height)
	}
	if len(blocks) > 0 && last-first+1 < len(blocks) {
		title += fmt.Sprintf(" (%d to %d of %d)", first+1, last+1, len(blocks))
	}
	lines := heading(title)
	if len(blocks) > 0 { // the chosen row matters more than its heading
		lines = lines[:max(0, min(len(lines), height-1-len(blocks[p.at])))]
	}
	for i := first; i <= last && i < len(blocks); i++ {
		lines = append(lines, blocks[i]...)
	}
	for _, line := range foot {
		lines = append(lines, m.page.Toned(render.Info, fit(line, width-1)))
	}
	lines = lines[:min(len(lines), max(1, height-1))]
	p.height = len(lines)
	out.WriteString(strings.Join(lines, "\r\n") + "\r\n")
	io.WriteString(m.stdout, out.String())
}

// around gives the first and last of the rows round one that fit in a number of lines together.
func around(blocks [][]string, at, room int) (first, last int) {
	first, last = at, at
	if len(blocks) == 0 {
		return first, last
	}
	used := len(blocks[at])
	for grew := true; grew; {
		grew = false
		if last+1 < len(blocks) && used+len(blocks[last+1]) <= room {
			last++
			used += len(blocks[last])
			grew = true
		}
		if first > 0 && used+len(blocks[first-1]) <= room {
			first--
			used += len(blocks[first])
			grew = true
		}
	}
	return first, last
}

// fit cuts text to a number of columns.
func fit(text string, width int) string {
	if width < 1 || render.Width(text) <= width {
		return text
	}
	used := 0
	for i, r := range text {
		if used += render.Width(string(r)); used >= width {
			return text[:i] + "…"
		}
	}
	return text
}
