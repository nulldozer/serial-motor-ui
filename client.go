package main

import (
	"errors"
	"strings"
	"sync"

	"go.bug.st/serial"
)

// client owns the serial connection. The callbacks run on the reader
// goroutine, not the UI thread.
type client struct {
	onData func(string)
	onLost func(error) // the port failed, for example because it was unplugged

	mu   sync.Mutex
	port serial.Port
}

func (c *client) connect(name string, baud int) error {
	port, err := serial.Open(name, &serial.Mode{BaudRate: baud})
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.port = port
	c.mu.Unlock()
	go c.read(port)
	return nil
}

// disconnect closes the port and reports whether one was open.
func (c *client) disconnect() bool {
	c.mu.Lock()
	port := c.port
	c.port = nil
	c.mu.Unlock()
	if port == nil {
		return false
	}
	port.Close()
	return true
}

func (c *client) isCurrent(port serial.Port) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.port == port
}

func (c *client) send(line string) error {
	c.mu.Lock()
	port := c.port
	c.mu.Unlock()
	if port == nil {
		return errors.New("not connected")
	}
	_, err := port.Write([]byte(line + "\n"))
	return err
}

func (c *client) read(port serial.Port) {
	buf := make([]byte, 1024)
	for {
		n, err := port.Read(buf)
		if !c.isCurrent(port) {
			return // closed by disconnect
		}
		if err == nil && n == 0 {
			err = errors.New("port closed")
		}
		if err != nil {
			c.onLost(err)
			return
		}
		// libui adds its own carriage returns on Windows.
		c.onData(strings.ReplaceAll(string(buf[:n]), "\r", ""))
	}
}
