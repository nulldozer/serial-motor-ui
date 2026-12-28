package main

import "github.com/andlabs/ui"

type motorTab struct {
	mode    *ui.Combobox
	amount  *ui.Entry
	rate    *ui.Entry
	unit    *ui.Label
	sendBtn *ui.Button
	message *ui.Label
}

func newMotorTab(send func(string) error) (*motorTab, ui.Control) {
	t := &motorTab{
		mode:    ui.NewCombobox(),
		amount:  ui.NewEntry(),
		rate:    ui.NewEntry(),
		unit:    ui.NewLabel(""),
		sendBtn: ui.NewButton("Send"),
		message: ui.NewLabel(""),
	}
	t.mode.Append("Revolutions")
	t.mode.Append("Steps")
	t.mode.SetSelected(int(revolutions))
	t.mode.OnSelected(func(*ui.Combobox) { t.setDefaults() })
	t.setDefaults()

	t.sendBtn.OnClicked(func(*ui.Button) {
		command, err := moveCommand(mode(t.mode.Selected()), t.amount.Text(), t.rate.Text())
		if err == nil {
			err = send(command)
		}
		if err != nil {
			t.message.SetText("Not sent: " + err.Error())
			return
		}
		t.message.SetText("Sent " + command)
	})

	grid := ui.NewGrid()
	grid.SetPadded(true)
	grid.Append(t.mode, 0, 0, 1, 1, false, ui.AlignFill, false, ui.AlignFill)
	grid.Append(t.amount, 1, 0, 1, 1, true, ui.AlignFill, false, ui.AlignCenter)
	grid.Append(ui.NewLabel("Rate"), 0, 1, 1, 1, false, ui.AlignFill, false, ui.AlignFill)
	grid.Append(t.rate, 1, 1, 1, 1, true, ui.AlignFill, false, ui.AlignCenter)
	grid.Append(t.unit, 2, 1, 1, 1, false, ui.AlignFill, false, ui.AlignFill)

	box := ui.NewVerticalBox()
	box.SetPadded(true)
	box.Append(grid, false)
	box.Append(ui.NewLabel("Use a negative number to reverse direction."), false)
	box.Append(t.sendBtn, false)
	box.Append(t.message, false)
	return t, box
}

// setDefaults fills in one revolution at 60 RPM, in the selected mode's units.
func (t *motorTab) setDefaults() {
	if mode(t.mode.Selected()) == steps {
		t.amount.SetText("1600")
		t.rate.SetText("1600")
		t.unit.SetText("steps/s")
	} else {
		t.amount.SetText("1")
		t.rate.SetText("60")
		t.unit.SetText("RPM")
	}
}
