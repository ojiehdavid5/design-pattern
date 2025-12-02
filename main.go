package main

import (
	"fmt"
	"sync"
)

//abstract factory pattern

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

//singleton pattern

type Singleton struct {
	value int
}

var instance *Singleton
var once sync.Once
var createCount int // counts how many times the instance is created

func GetInstance() *Singleton {
	once.Do(func() {
		createCount++
		fmt.Println("Creating instance... count:", createCount)
		instance = &Singleton{value: createCount}
	})
	return instance
}
func main() {
	var factory GUIFactory = WinFactory{}
	btn := factory.CreateButton()
	btn.Paint() // "Button: Windows"



	
	s1 := GetInstance()
	s2 := GetInstance()

	fmt.Println(s1 == s2) // true
	fmt.Println(s1.value) // "I am the singleton instance"
}
