package tui

import (
	"image/color"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/rickthegreatest/boxmaid"
)

func TestModelFitsAndPans(t *testing.T) {
	src := "flowchart LR\n  A[Collect the signals] --> B[Resolve them] --> C[Persist] --> D[Publish the outcome event] --> E[Notify]"
	m := New(src)
	m.SetSize(60, 10)
	if m.Err() != nil {
		t.Fatal(m.Err())
	}
	if w := m.Picture().W; w > 60 {
		t.Fatalf("the model should redraw to fit 60 columns, got %d", w)
	}
	v := ansi.Strip(m.View())
	if !strings.Contains(v, "Collect") {
		t.Fatalf("view:\n%s", v)
	}
	if strings.Count(v, "\n") > 9 {
		t.Fatal("the view is taller than its size")
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
	if ansi.Strip(m.View()) == v && m.Picture().H > 10 {
		t.Fatal("page down should scroll a tall diagram")
	}
}

func TestViewportSizeAndOptionChanges(t *testing.T) {
	m := New("graph LR\nA-->B")
	for _, size := range [][2]int{{0, 5}, {30, 0}, {-2, -1}} {
		m.SetSize(size[0], size[1])
		if got := m.View(); got != "" {
			t.Fatalf("zero viewport %v: %q", size, got)
		}
	}
	m.SetSize(30, 8)
	if strings.Count(m.View(), "\n") != 7 {
		t.Fatal("viewport must keep its allocated height")
	}
	m.SetOptions(boxmaid.Options{ASCII: true})
	if strings.Contains(m.View(), "┌") || !strings.Contains(m.View(), "+") {
		t.Fatalf("option change did not refresh the view: %s", m.View())
	}
	m.SetSource("not-a-diagram")
	if m.Err() == nil || ansi.StringWidth(strings.Split(m.View(), "\n")[0]) > 30 {
		t.Fatalf("error must be clipped to the viewport: %q", m.View())
	}
}

func TestStylesFollowTheBackground(t *testing.T) {
	m := New("graph LR\nA-->B")
	m.SetSize(30, 8)
	if m.Init() == nil {
		t.Fatal("Init must ask for the background color")
	}
	dark := m.View()
	light, _ := m.Update(tea.BackgroundColorMsg{Color: color.White})
	if light.View() == dark || ansi.Strip(light.View()) != ansi.Strip(dark) {
		t.Fatal("a light background must change the colors and nothing else")
	}
	if again, _ := light.Update(tea.BackgroundColorMsg{Color: color.Black}); again.View() != dark {
		t.Fatal("a dark background must bring the dark styles back")
	}
	m.SetStyles(DefaultStyles(true))
	if own, _ := m.Update(tea.BackgroundColorMsg{Color: color.White}); own.View() != dark {
		t.Fatal("styles set by the application must stay")
	}
}

func TestDefaultKeysAndWheel(t *testing.T) {
	m := New("graph TD\nA-->B-->C-->D-->E")
	m.SetSize(20, 5)
	for _, msg := range []tea.Msg{
		tea.KeyPressMsg{Code: tea.KeyDown}, tea.KeyPressMsg{Code: 'j', Text: "j"},
		tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}, tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl},
		tea.MouseWheelMsg{Button: tea.MouseWheelDown}, tea.KeyPressMsg{Code: 'G', Text: "G"},
	} {
		if next, _ := m.Update(msg); next.y == 0 {
			t.Errorf("%T %v did not scroll", msg, msg)
		}
	}
}
