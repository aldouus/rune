package main

import (
	"strconv"
	"strings"

	"github.com/anomalyco/rune/go"
	"github.com/anomalyco/rune/go/ui"
)

type Counter struct {
	Name     string
	Count    int
	greeting string
}

func (c *Counter) Increment() { c.Count++ }

func (c *Counter) Submit() {
	who := strings.TrimSpace(c.Name)
	if who == "" {
		who = "Go"
	}
	c.greeting = "Hello, " + who
}

func (c *Counter) View() ui.Element {
	return ui.Column(
		ui.Text(c.greeting).FontSize(24).SemiBold().Color("#24273d").Heading(),
		ui.Text(strconv.Itoa(c.Count)).FontSize(56).Bold().Color("#4942c8").Status(),
		ui.TextField("Your name", &c.Name).
			Size(240, 44).PaddingX(12).Radius(10).Background("#ffffff").
			Color("#24273d").PlaceholderColor("#646680").
			Named("name").OnSubmit(c.Submit),
		ui.Button("Add one", c.Increment).
			Size(240, 48).Radius(12).Background("#4942c8").
			Color("#ffffff").FontSize(16).SemiBold().Named("add"),
	).FullSize().Padding(28).Gap(16).Center().Background("#f4f5fa")
}

func counter() (rune.App, error) {
	c := &Counter{greeting: "Hello, Go"}
	return ui.NewApp(rune.Options{Title: "Rune · Go", Width: 440, Height: 440}, c.View)
}
