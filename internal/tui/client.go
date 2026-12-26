// Package tui provides the keyboard-first terminal client.
package tui

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/gdamore/tcell/v2"

	"github.com/tmasterson/go-chirp/internal/radio"
)

type Action uint8

const (
	ActionNone Action = iota
	ActionQuit
	ActionMoveUp
	ActionMoveDown
)

type Model struct {
	Title    string
	Memories []radio.Memory
	Selected int
	Status   string
}

func NewModel(title string, memories []radio.Memory) *Model {
	return &Model{Title: title, Memories: append([]radio.Memory(nil), memories...)}
}

func (m *Model) HandleKey(event *tcell.EventKey) Action {
	switch event.Key() {
	case tcell.KeyEscape:
		return ActionQuit
	case tcell.KeyUp:
		m.move(-1)
		return ActionMoveUp
	case tcell.KeyDown:
		m.move(1)
		return ActionMoveDown
	}
	switch event.Rune() {
	case 'q', 'Q':
		return ActionQuit
	case 'k':
		m.move(-1)
		return ActionMoveUp
	case 'j':
		m.move(1)
		return ActionMoveDown
	}
	return ActionNone
}

func (m *Model) move(delta int) {
	if len(m.Memories) == 0 {
		m.Selected = 0
		return
	}
	m.Selected += delta
	if m.Selected < 0 {
		m.Selected = 0
	}
	if m.Selected >= len(m.Memories) {
		m.Selected = len(m.Memories) - 1
	}
}

type Client struct {
	Screen  tcell.Screen
	Model   *Model
	NoColor bool
}

func (c *Client) Run(ctx context.Context) error {
	if c.Screen == nil || c.Model == nil {
		return errors.New("TUI screen and model are required")
	}
	if err := c.Screen.Init(); err != nil {
		return fmt.Errorf("initialize terminal: %w", err)
	}
	defer c.Screen.Fini()
	if err := ctx.Err(); err != nil {
		return err
	}
	runCtx, stop := context.WithCancel(ctx)
	defer stop()
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-runCtx.Done():
			c.Screen.PostEvent(tcell.NewEventInterrupt(nil))
		case <-done:
		}
	}()
	c.draw()
	for {
		event := c.Screen.PollEvent()
		switch event := event.(type) {
		case *tcell.EventKey:
			if c.Model.HandleKey(event) == ActionQuit {
				return nil
			}
			c.draw()
		case *tcell.EventResize:
			c.Screen.Sync()
			c.draw()
		case *tcell.EventInterrupt:
			if err := runCtx.Err(); err != nil {
				return err
			}
			return nil
		}
	}
}

func (c *Client) draw() {
	c.Screen.Clear()
	style := tcell.StyleDefault
	if !c.NoColor {
		style = style.Foreground(tcell.ColorLightCyan)
	}
	c.write(0, 0, style, c.Model.Title)
	c.write(0, 1, tcell.StyleDefault, "Up/Down or j/k: select   q/Esc: quit")
	for index, memory := range c.Model.Memories {
		prefix := " "
		rowStyle := tcell.StyleDefault
		if index == c.Model.Selected {
			prefix = ">"
			rowStyle = c.selectedStyle()
		}
		line := fmt.Sprintf("%s %d %-12s %dHz %s",
			prefix, memory.Number, memory.Name, memory.FrequencyHz, memory.Mode)
		c.writeRow(index+2, rowStyle, line)
	}
	if c.Model.Selected >= 0 && c.Model.Selected < len(c.Model.Memories) {
		c.Screen.ShowCursor(0, c.Model.Selected+2)
	} else {
		c.Screen.HideCursor()
	}
	statusLine := c.Model.Status
	if statusLine == "" {
		statusLine = "Ready"
	}
	c.write(0, len(c.Model.Memories)+3, tcell.StyleDefault, statusLine)
	c.Screen.Show()
}

func (c *Client) selectedStyle() tcell.Style {
	if c.NoColor {
		return tcell.StyleDefault.Reverse(true)
	}
	return tcell.StyleDefault.Foreground(tcell.ColorBlack).
		Background(tcell.ColorLightCyan).
		Bold(true)
}

func (c *Client) writeRow(y int, style tcell.Style, text string) {
	width, _ := c.Screen.Size()
	if width < 1 {
		return
	}
	runes := []rune(text)
	if len(runes) > width {
		runes = runes[:width]
	}
	for x, character := range runes {
		c.Screen.SetContent(x, y, character, nil, style)
	}
	for x := len(runes); x < width; x++ {
		c.Screen.SetContent(x, y, ' ', nil, style)
	}
}

func (c *Client) write(x, y int, style tcell.Style, text string) {
	for index, character := range text {
		c.Screen.SetContent(x+index, y, character, nil, style)
	}
}

func RenderPlain(model *Model, width, height int) []string {
	if width < 1 || height < 1 {
		return nil
	}
	lines := []string{model.Title, "Up/Down or j/k: select   q/Esc: quit"}
	for index, memory := range model.Memories {
		prefix := " "
		if index == model.Selected {
			prefix = ">"
		}
		lines = append(lines, prefix+" "+strconv.Itoa(memory.Number)+" "+memory.Name)
	}
	return lines
}
