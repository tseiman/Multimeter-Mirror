package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Stacked, wrapping labels avoid a fixed label column taking the entry's width.
// A vertical scroller can then constrain the whole form to small phone screens.
func newSettingsForm(items ...*widget.FormItem) *fyne.Container {
	form := container.NewVBox()
	for _, item := range items {
		appendSettingsField(form, item.Text, item.Widget)
	}
	return form
}
func appendSettingsField(form *fyne.Container, text string, control fyne.CanvasObject) {
	label := widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	label.Wrapping = fyne.TextWrapWord
	form.Add(container.NewVBox(label, control))
}
