package main

import (
	"fmt"
	"strconv"

	"github.com/andlabs/ui"
	_ "github.com/andlabs/ui/winmanifest"
	"go.bug.st/serial"
)

var baudRates = []int{115200, 250000, 57600, 38400, 19200, 9600}

// app is the main window. Everything here runs on the UI thread.
type app struct {
	client client
	ports  []string

	status        *ui.Label
	connectionBox *ui.Box
	port          *ui.Combobox
	baud          *ui.Combobox
	connectBtn    *ui.Button
	refreshBtn    *ui.Button
	motor         *motorTab
	serial        *serialTab
}

func main() {
	if err := ui.Main(func() { new(app).build() }); err != nil {
		panic(err)
	}
}

func (a *app) build() {
	a.client.onData = func(text string) {
		ui.QueueMain(func() { a.serial.log.Append(text) })
	}
	a.client.onLost = func(err error) {
		ui.QueueMain(func() { a.disconnect(fmt.Sprintf("Connection lost: %v", err)) })
	}

	window := ui.NewWindow("Serial Motor UI", 640, 480, true)
	window.SetMargined(true)
	window.OnClosing(func(*ui.Window) bool {
		a.client.disconnect()
		ui.Quit()
		return true
	})
	ui.OnShouldQuit(func() bool {
		a.client.disconnect()
		window.Destroy()
		return true
	})

	a.status = ui.NewLabel("Disconnected")
	a.connectionBox = ui.NewVerticalBox()
	a.connectionBox.Append(a.connectionGrid(""), false)

	var motor, monitor ui.Control
	a.motor, motor = newMotorTab(a.send)
	a.serial, monitor = newSerialTab(a.send)
	tabs := ui.NewTab()
	tabs.Append("Motor Control", motor)
	tabs.Append("Serial Monitor", monitor)
	tabs.SetMargined(0, true)
	tabs.SetMargined(1, true)

	box := ui.NewVerticalBox()
	box.SetPadded(true)
	box.Append(a.status, false)
	box.Append(a.connectionBox, false)
	box.Append(tabs, true)
	window.SetChild(box)

	a.setConnected(false)
	a.refreshPorts()
	window.Show()
}

func (a *app) connectionGrid(selectedPort string) ui.Control {
	a.port = ui.NewCombobox()
	selected := 0
	for i, port := range a.ports {
		a.port.Append(port)
		if port == selectedPort {
			selected = i
		}
	}
	// Select last: on macOS, appending clears the selection.
	if len(a.ports) > 0 {
		a.port.SetSelected(selected)
	}
	a.baud = ui.NewCombobox()
	for _, baud := range baudRates {
		a.baud.Append(strconv.Itoa(baud))
	}
	a.baud.SetSelected(0)

	a.connectBtn = ui.NewButton("Connect")
	a.connectBtn.OnClicked(func(*ui.Button) {
		if !a.client.disconnect() {
			a.connect()
			return
		}
		a.disconnect("Disconnected")
	})
	a.refreshBtn = ui.NewButton("Refresh")
	a.refreshBtn.OnClicked(func(*ui.Button) { a.refreshPorts() })

	grid := ui.NewGrid()
	grid.SetPadded(true)
	grid.Append(ui.NewLabel("Serial Port"), 0, 0, 1, 1, false, ui.AlignFill, false, ui.AlignFill)
	grid.Append(a.port, 1, 0, 1, 1, true, ui.AlignFill, false, ui.AlignFill)
	grid.Append(a.connectBtn, 2, 0, 1, 1, false, ui.AlignFill, false, ui.AlignFill)
	grid.Append(ui.NewLabel("Baud Rate"), 0, 1, 1, 1, false, ui.AlignFill, false, ui.AlignFill)
	grid.Append(a.baud, 1, 1, 1, 1, true, ui.AlignFill, false, ui.AlignFill)
	grid.Append(a.refreshBtn, 2, 1, 1, 1, false, ui.AlignFill, false, ui.AlignFill)
	return grid
}

// refreshPorts rebuilds the grid because libui can't clear a dropdown.
func (a *app) refreshPorts() {
	ports, err := serial.GetPortsList()
	if err != nil {
		a.status.SetText(fmt.Sprintf("Unable to list ports: %v", err))
		return
	}
	selected := a.selectedPort()
	a.ports = ports
	a.connectionBox.Delete(0)
	a.connectionBox.Append(a.connectionGrid(selected), false)
	if len(ports) == 0 {
		a.status.SetText("No serial ports found")
	} else {
		a.status.SetText("Disconnected")
	}
}

func (a *app) selectedPort() string {
	if i := a.port.Selected(); i >= 0 && i < len(a.ports) {
		return a.ports[i]
	}
	return ""
}

func (a *app) connect() {
	port, baud := a.selectedPort(), baudRates[a.baud.Selected()]
	if port == "" {
		a.status.SetText("Select a serial port before connecting")
		return
	}
	if err := a.client.connect(port, baud); err != nil {
		a.status.SetText(fmt.Sprintf("Failed to open %s: %v", port, err))
		return
	}
	a.status.SetText(fmt.Sprintf("Connected to %s @ %d baud", port, baud))
	a.setConnected(true)
}

func (a *app) disconnect(status string) {
	a.client.disconnect()
	a.status.SetText(status)
	a.setConnected(false)
}

func (a *app) setConnected(connected bool) {
	setEnabled := func(enabled bool, controls ...ui.Control) {
		for _, c := range controls {
			if enabled {
				c.Enable()
			} else {
				c.Disable()
			}
		}
	}
	setEnabled(!connected, a.port, a.baud, a.refreshBtn)
	setEnabled(connected, a.motor.sendBtn, a.serial.sendBtn)
	if connected {
		a.connectBtn.SetText("Disconnect")
	} else {
		a.connectBtn.SetText("Connect")
	}
}

// send sends one line and shows it in the serial monitor.
func (a *app) send(line string) error {
	if err := a.client.send(line); err != nil {
		a.serial.log.Append(fmt.Sprintf("Not sent: %v\n", err))
		return err
	}
	a.serial.log.Append("> " + line + "\n")
	return nil
}
