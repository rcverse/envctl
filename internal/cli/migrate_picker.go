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
	errMenuStopped  = errors.New("Stopped.")
	errMenuTimedOut = errors.New("Time ran out.")
)

// readMenu drops anything typed early, shows the screen, then hands typed keys to handle until it
// reports that it is done. The terminal is back in its normal mode whenever readMenu returns, a signal
// included.
func readMenu(stdin *os.File, timeout time.Duration, show func(), handle func(key menuKey, char byte) (done bool)) (result error) {
	fd := int(stdin.Fd())
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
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
		case 0x03, 0x04, 'q', 'Q':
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
				continue
			}
		}
		if key == keyQuit {
			return errMenuStopped
		}
		if handle(key, char) {
			return nil
		}
	}
}

// confirm asks a yes-or-no question where anything but y means no.
func (m *migration) confirm(question string) error {
	yes := false
	err := readMenu(os.Stdin, migrateTimeout, func() { fmt.Fprint(m.stdout, "\r\n  "+question) }, func(key menuKey, char byte) bool {
		yes = char == 'y' || char == 'Y'
		return yes || key == keyEnter || char == 'n' || char == 'N'
	})
	if err == nil && !yes {
		err = errMenuStopped
	}
	if err == nil {
		fmt.Fprintln(m.stdout, "y")
	} else {
		fmt.Fprintln(m.stdout, "n")
	}
	return err
}

type picker struct {
	title  string
	rows   []*migrateRow
	others []*migrateRow // shown on request
	scopes bool          // moving, so scope and value can be chosen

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

func (p *picker) run(m *migration) error {
	return readMenu(os.Stdin, migrateTimeout, func() { p.draw(m) }, func(key menuKey, char byte) bool {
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
	return ""
}

// draw replaces the previous drawing. Lines are cut to the window and rows scroll within it, because
// moving the cursor up only works for lines that are still on the screen.
func (p *picker) draw(m *migration) {
	width, height := 80, 24
	if file, ok := m.stdout.(*os.File); ok {
		if w, h, err := term.GetSize(int(file.Fd())); err == nil && w > 0 && h > 0 {
			width, height = w, h
		}
	}
	nameWidth := 0
	for _, row := range p.rows {
		nameWidth = max(nameWidth, len(row.name))
	}
	nameWidth = min(nameWidth, max(12, width/2-8))
	keys := "↑↓ Go   Space Tick   Enter Next   Q Quit"
	foot := []string{}
	if p.scopes {
		keys = "↑↓ Go   Space Tick   S Scope   Enter Next   Q Quit"
		foot = append(foot, "", "  Shell: loads in every new terminal.  Command: only when you name it.")
	}
	if len(p.others) > 0 {
		foot = append(foot, "  Press A to show "+render.Counted(len(p.others), "variable that is probably not a key.", "variables that are probably not keys."))
	}
	head := []string{"", "  " + keys}
	room := max(1, height-len(head)-len(foot)-3)

	type block struct{ lines []string }
	var blocks []block
	for i, row := range p.rows {
		pointer, tick, scope := "  ", "[ ]", "       "
		if i == p.at {
			pointer = "> "
		}
		if row.ticked {
			tick = "[x]"
		}
		if p.scopes && (row.ticked || row.state != migrateNew) {
			scope = fmt.Sprintf("%-7s", scopeTitle(row.policy))
		}
		text := fmt.Sprintf("%s%s %-*s %s  %s", pointer, tick, nameWidth, fit(row.name, nameWidth), scope, row.where())
		b := block{lines: []string{m.r.Row(fit(text, width-1), i == p.at)}}
		if hint := row.hint(); hint != "" {
			b.lines = append(b.lines, m.r.Hint(fit("      "+hint, width-1)))
		}
		blocks = append(blocks, b)
	}
	// Show the chosen row and as many neighbours as fit.
	first, last := p.at, p.at
	if len(blocks) > 0 {
		used := len(blocks[p.at].lines)
		for grew := true; grew; {
			grew = false
			if last+1 < len(blocks) && used+len(blocks[last+1].lines) <= room {
				last++
				used += len(blocks[last].lines)
				grew = true
			}
			if first > 0 && used+len(blocks[first-1].lines) <= room {
				first--
				used += len(blocks[first].lines)
				grew = true
			}
		}
	}
	var out strings.Builder
	if p.height > 0 {
		fmt.Fprintf(&out, "\r\x1b[%dA\x1b[J", p.height)
	}
	title := p.title
	if len(blocks) > 0 && last-first+1 < len(blocks) {
		title += fmt.Sprintf(" (%d to %d of %d)", first+1, last+1, len(blocks))
	}
	lines := []string{m.r.Title("◇", fit(title, width-5)), m.r.Faint(fit(head[1], width-1))}
	for i := first; i <= last && i < len(blocks); i++ {
		lines = append(lines, blocks[i].lines...)
	}
	for _, line := range foot {
		lines = append(lines, m.r.Faint(fit(line, width-1)))
	}
	p.height = len(lines)
	out.WriteString(strings.Join(lines, "\r\n") + "\r\n")
	io.WriteString(m.stdout, out.String())
}

// fit cuts text to a number of characters.
func fit(text string, width int) string {
	runes := []rune(text)
	if width < 1 || len(runes) <= width {
		return text
	}
	return string(runes[:width-1]) + "…"
}
