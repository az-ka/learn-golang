package learnbasic

import "fmt"

func Operator() {
	aritmatika()
	comparation()
	logic()
}

func aritmatika() {
	var value = (((2+6)%3)*4 - 2) / 3

	fmt.Println(value)
}

func comparation() {
	var value = (((2+6)%3)*4 - 2) / 3
	var isEqual = (value == 2)

	fmt.Printf("nilai %d (%t) \n", value, isEqual)
}

func logic() {
	var left = false
	var right = true

	leftAndRight := left && right

	leftOrRight := left || right

	notLeft := !left
	notRight := !right

	fmt.Println(leftAndRight, leftOrRight, notLeft, notRight)
}
