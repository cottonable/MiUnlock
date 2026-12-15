package helpers

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// this is some fucking bullshit, this is literally code from fyne docs, but they just couldn't make it an actual function lmao wtf
// from here if anyone's interested: https://docs.fyne.io/extend/numerical-entry/
// not like anyone is going to read this either way, everyone uses ai now

type NumericalEntry struct {
	widget.Entry
}

func NewNumericalEntry() *NumericalEntry {
	entry := &NumericalEntry{}
	entry.ExtendBaseWidget(entry)
	return entry
}

func (e *NumericalEntry) TypedRune(r rune) {
	if (r >= '0' && r <= '9') || r == '.' || r == ',' {
		e.Entry.TypedRune(r)
	}
}

func (e *NumericalEntry) TypedShortcut(shortcut fyne.Shortcut) {
	paste, ok := shortcut.(*fyne.ShortcutPaste)
	if !ok {
		e.Entry.TypedShortcut(shortcut)
		return
	}

	content := paste.Clipboard.Content()
	if _, err := strconv.ParseFloat(content, 64); err == nil {
		e.Entry.TypedShortcut(shortcut)
	}
}

// quick small function for appending and scrolling to the bottom of the logs thingy

func AppendAndScroll(w *widget.Entry, t string) {
	fyne.Do(func() {
		w.Append(t)
		w.CursorRow = 200
		w.Refresh()
	})
}
