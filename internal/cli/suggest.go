package cli

import "strings"

// commandNames are the commands a person can type, in the order of the first help page.
var commandNames = []string{"set", "list", "peek", "scope", "hide", "unhide", "remove", "migrate", "scan", "run", "export", "ask", "backup", "restore", "load", "doctor", "manifest", "skill", "help"}

// nearCommand is the one command that a mistyped word is close to, or nothing. It allows one slip, two in a
// longer word, and letters left out, such as ls for list.
func nearCommand(typed string) string {
	typed = strings.ToLower(typed)
	// Someone who types get wants to see a value, and set would replace it.
	if len(typed) < 2 || typed == "get" {
		return ""
	}
	near, best := "", 4
	for _, name := range commandNames {
		far := slips(typed, name)
		switch sameStart := typed[0] == name[0]; {
		case far == 1, far == 2 && sameStart && len(typed) >= 5:
		case sameStart && leavesOut(typed, name):
			far = 3
		default:
			continue
		}
		if far < best {
			near, best = name, far
		} else if far == best {
			near = ""
		}
	}
	return near
}

// slips counts the letters added, left out, changed or swapped with the next one between two words.
func slips(a, b string) int {
	before, last := make([]int, len(b)+1), make([]int, len(b)+1)
	for j := range last {
		last[j] = j
	}
	for i := 1; i <= len(a); i++ {
		row := make([]int, len(b)+1)
		row[0] = i
		for j := 1; j <= len(b); j++ {
			change := 1
			if a[i-1] == b[j-1] {
				change = 0
			}
			row[j] = min(last[j]+1, row[j-1]+1, last[j-1]+change)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				row[j] = min(row[j], before[j-2]+1)
			}
		}
		before, last = last, row
	}
	return last[len(b)]
}

// leavesOut reports whether short is long with letters left out.
func leavesOut(short, long string) bool {
	at := 0
	for i := 0; i < len(long) && at < len(short); i++ {
		if long[i] == short[at] {
			at++
		}
	}
	return at == len(short)
}
