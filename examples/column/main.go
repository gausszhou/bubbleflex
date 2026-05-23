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
		Width(3).
		Height(5).
		Align(lipgloss.Center).
		AlignVertical(lipgloss.Center).
		Render("A")
	boxB := lipgloss.NewStyle().
		Background(lipgloss.Color("#00FF00")).
		Foreground(lipgloss.Color("#000000")).
		Bold(true).
		Width(3).
		Height(3).
		Align(lipgloss.Center).
		AlignVertical(lipgloss.Center).
		Render("B")
	boxC := lipgloss.NewStyle().
		Background(lipgloss.Color("#0000FF")).
		Foreground(lipgloss.Color("#FFFFFF")).
		Bold(true).
		Width(3).
		Height(5).
		Align(lipgloss.Center).
		AlignVertical(lipgloss.Center).
		Render("C")

	type example struct {
		name  flex.Align
		label string
	}

	examples := []example{
		{flex.Start, "flex-start"},
		{flex.End, "flex-end"},
		{flex.Center, "center"},
		{flex.SpaceBetween, "space-between"},
		{flex.SpaceAround, "space-around"},
		{flex.SpaceEvenly, "space-evenly"},
	}

	var items []string

	for _, jc := range examples {
		c := flex.New(flex.Column).
			JustifyContent(jc.name).
			Height(31).
			Gap(1).
			Join(boxA, boxB, boxC)
		items = append(items, container(c))
	}

	row := flex.New(flex.Row).Gap(1).Join(items...)
	fmt.Println(row)
}
