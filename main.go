package main

import (
	"fmt"
)

type ShapeStruct struct{}

type Rectangle struct {
	length int
	width  int
}

func (s ShapeStruct) Area() int {
	fmt.Println("This is a shape struct")
	return 0
}
func main() {
	fmt.Println("Hello Welcome to this use interface main interface")
}
