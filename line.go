package ntfilepicker

import (
	"slices"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

// line is what is typed into the filter, and where its cursor is, counted in
// letters (runes). It edits with a shell's keys; the views draw it. Edits make
// new text, never changing the old: a copy of the chooser keeps its own.
type line struct {
	text []rune
	pos  int
}

func (l line) String() string { return string(l.text) }

// set puts in text, as one clean line, with the cursor at its end.
func (l *line) set(s string) {
	l.text = oneLine([]rune(s))
	l.pos = len(l.text)
}

// edit takes a key or a paste. Keys it has no use for change nothing.
func (l *line) edit(msg tea.Msg) {
	switch msg := msg.(type) {
	case tea.PasteMsg:
		l.insert(msg.Content)
	case tea.KeyPressMsg:
		switch msg.String() {
		case "left", "ctrl+b":
			l.pos = max(0, l.pos-1)
		case "right", "ctrl+f":
			l.pos = min(len(l.text), l.pos+1)
		case "alt+left", "ctrl+left", "alt+b":
			l.pos = l.wordStart()
		case "alt+right", "ctrl+right", "alt+f":
			l.pos = l.wordEnd()
		case "home", "ctrl+a":
			l.pos = 0
		case "end", "ctrl+e":
			l.pos = len(l.text)
		case "backspace", "shift+backspace", "ctrl+h":
			if l.pos > 0 {
				l.cut(l.pos-1, l.pos)
			}
		case "delete", "ctrl+d":
			if l.pos < len(l.text) {
				l.cut(l.pos, l.pos+1)
			}
		case "alt+backspace", "ctrl+w", "ctrl+backspace":
			l.cut(l.wordStart(), l.pos)
		case "alt+delete", "alt+d", "ctrl+delete":
			l.cut(l.pos, l.wordEnd())
		case "ctrl+u":
			l.cut(0, l.pos)
		case "ctrl+k":
			l.cut(l.pos, len(l.text))
		default:
			l.insert(msg.Text)
		}
	}
}

func (l *line) insert(s string) {
	add := oneLine([]rune(s))
	if len(add) == 0 {
		return
	}
	l.text = slices.Concat(l.text[:l.pos], add, l.text[l.pos:])
	l.pos += len(add)
}

// cut takes out the letters from i up to j, leaving the cursor at i.
func (l *line) cut(i, j int) {
	l.text = slices.Concat(l.text[:i], l.text[j:])
	l.pos = i
}

// wordStart is where the word before the cursor starts, past any spaces.
func (l line) wordStart() int {
	i := l.pos
	for i > 0 && unicode.IsSpace(l.text[i-1]) {
		i--
	}
	for i > 0 && !unicode.IsSpace(l.text[i-1]) {
		i--
	}
	return i
}

// wordEnd is where the word after the cursor ends, past any spaces.
func (l line) wordEnd() int {
	i := l.pos
	for i < len(l.text) && unicode.IsSpace(l.text[i]) {
		i++
	}
	for i < len(l.text) && !unicode.IsSpace(l.text[i]) {
		i++
	}
	return i
}

// oneLine makes tabs and line breaks spaces, and drops other control
// characters and broken bytes: what is typed is one line of letters.
func oneLine(rs []rune) []rune {
	out := make([]rune, 0, len(rs))
	for _, r := range rs {
		switch {
		case r == '\t' || r == '\r' || r == '\n':
			out = append(out, ' ')
		case r == utf8.RuneError || unicode.IsControl(r):
		default:
			out = append(out, r)
		}
	}
	return out
}
