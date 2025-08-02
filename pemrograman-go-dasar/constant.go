package learnbasic

import "fmt"

func Constant() {
	constType()
	multiConst()
}

func constType() {
	const pi float32 = 3.14159
	const speedOfLight float64 = 299792458

	fmt.Println(pi, speedOfLight)
}

func multiConst() {
	const (
		isExist        = true
		page    uint16 = 1
		limit   uint8  = 10
	)

	fmt.Println(isExist, page, limit)

	const (
		first = iota
		second
		third
		fourth int8 = 4
		fifth
	)

	fmt.Println(first, second, third, fourth, fifth)

	const (
		monday = iota + 1
		tuesday
		wednesday
		thursday
		friday
		saturday
		sunday
	)

	fmt.Println(monday, tuesday, wednesday, thursday, friday, saturday, sunday)

	const (
		a = iota
		b
		c = iota + 10
		d
		e
		f
	)

	fmt.Println(a, b, c, d, f)

	const (
		small = iota*5 + 10
		medium
		large
	)

	fmt.Println(small, medium, large)

	const one, two = 1, 2
	const three, four string = "three", "four"

	fmt.Println(one, two, three, four)
}
