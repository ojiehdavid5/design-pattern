package main

import "fmt"

type Button interface {
	Paint()
}

type WinButton struct{}
func (WinButton) Paint() { fmt.Println("Button: Windows") }

type MacButton struct{}
func (MacButton) Paint() { fmt.Println("Button: MacOS") }

type GUIFactory interface {
	CreateButton() Button
}

type WinFactory struct{}
func (WinFactory) CreateButton() Button { return WinButton{} }

type MacFactory struct{}
func (MacFactory) CreateButton() Button { return MacButton{} }

func main() {
	var factory GUIFactory = WinFactory{}
	btn := factory.CreateButton()
	btn.Paint() // "Button: Windows"
}