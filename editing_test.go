package ntfilepicker_test

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"nimbleterminal.dev/ntfilepicker"
	"nimbleterminal.dev/ntfilepicker/internal/pickertest"
)

// A paste goes in where the cursor is, on one line: tabs and line breaks
// become spaces, and other control characters are dropped.
func TestPasteIsOneCleanLine(t *testing.T) {
	const paste = "a\tb\r\nc\x07d\x1b[31m\x00é"
	const clean = "a b  cd[31mé"
	fsys := pickertest.NewFS("d/a.txt")

	d := pickertest.New(t, ntfilepicker.New(fsys, "/d"), 60, 10)
	d.Type("<>")
	d.Press("left")
	d.Send(tea.PasteMsg{Content: paste})
	if got, want := d.M.FilterValue(), "<"+clean+">"; got != want {
		t.Fatalf("chooser paste = %q, want %q", got, want)
	}
	d.Type("!")
	if got, want := d.M.FilterValue(), "<"+clean+"!>"; got != want {
		t.Fatalf("cursor after the chooser's paste: %q, want %q", got, want)
	}

	p := pickertest.New(t, ntfilepicker.NewPathPicker(fsys, "/d"), 60, 10)
	p.Type("<>")
	p.Press("left")
	p.Send(tea.PasteMsg{Content: paste})
	if got, want := p.M.FilterValue(), "<"+clean+">"; got != want {
		t.Fatalf("path picker paste = %q, want %q", got, want)
	}
}

// SetFilter cleans what it is given as a paste is cleaned, and leaves the
// cursor at the end.
func TestSetFilterIsOneCleanLine(t *testing.T) {
	fsys := pickertest.NewFS("d/a.txt")
	d := pickertest.New(t, ntfilepicker.New(fsys, "/d"), 60, 10)
	d.Run(d.M.SetFilter("x\ty\nz\x07"))
	d.Type("!")
	if got, want := d.M.FilterValue(), "x y z!"; got != want {
		t.Fatalf("chooser SetFilter = %q, want %q", got, want)
	}

	p := pickertest.New(t, ntfilepicker.NewPathPicker(fsys, "/d"), 60, 10)
	p.Run(p.M.SetFilter("x\ty\nz\x07"))
	p.Type("!")
	if got, want := p.M.FilterValue(), "x y z!"; got != want {
		t.Fatalf("path picker SetFilter = %q, want %q", got, want)
	}
}
