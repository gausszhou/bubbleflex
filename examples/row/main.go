package main

import (
	"fmt"

	"charm.land/lipgloss/v2"
	"github.com/gausszhou/bubbleflex/flex"
)

func main() {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#888888")).
		Padding(0, 1).
		Render

	boxA := lipgloss.NewStyle().
		Background(lipgloss.Color("#FF0000")).
		Foreground(lipgloss.Color("#FFFFFF")).
		Bold(true).
		Render(" A ")
	boxB := lipgloss.NewStyle().
		Background(lipgloss.Color("#00FF00")).
		Foreground(lipgloss.Color("#000000")).
		Bold(true).
		Render(" B ")
	boxC := lipgloss.NewStyle().
		Background(lipgloss.Color("#0000FF")).
		Foreground(lipgloss.Color("#FFFFFF")).
		Bold(true).
		Render(" C ")

	for _, jc := range []struct {
		name  flex.Align
		label string
	}{
		{flex.Start, "flex-start"},
		{flex.End, "flex-end"},
		{flex.Center, "center"},
		{flex.SpaceBetween, "space-between"},
		{flex.SpaceAround, "space-around"},
		{flex.SpaceEvenly, "space-evenly"},
	} {
		r := flex.New(flex.Row).
			JustifyContent(jc.name).
			Width(50).
			Gap(1).
			Join(boxA, boxB, boxC)
		fmt.Printf("[%s]\n%s\n\n", jc.label, container(r))
	}
}
