package main

import (
	"strings"

	"github.com/andlabs/ui"
)

type serialTab struct {
	log     *ui.MultilineEntry
	input   *ui.Entry
	sendBtn *ui.Button
}

func newSerialTab(send func(string) error) (*serialTab, ui.Control) {
	t := &serialTab{
		log:     ui.NewNonWrappingMultilineEntry(),
		input:   ui.NewEntry(),
		sendBtn: ui.NewButton("Send"),
	}
	t.log.SetReadOnly(true)
	t.sendBtn.OnClicked(func(*ui.Button) {
		line := strings.TrimSpace(t.input.Text())
		if line != "" && send(line) == nil {
			t.input.SetText("")
		}
	})

	row := ui.NewHorizontalBox()
	row.SetPadded(true)
	row.Append(t.input, true)
	row.Append(t.sendBtn, false)

	box := ui.NewVerticalBox()
	box.SetPadded(true)
	box.Append(t.log, true)
	box.Append(row, false)
	return t, box
}
