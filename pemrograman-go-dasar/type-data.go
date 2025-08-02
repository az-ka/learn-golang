package learnbasic

import "fmt"

func TypeData() {
	nonDecimalType()
	decimalType()
	booleanType()
	stringType()
	nillType()
}

func nonDecimalType() {
	var positive8 uint8 = 255
	var negative8 int8 = -128
	var positive64 uint64 = 18446744073709551615
	var negative64 int64 = -9223372036854775808
	var byte byte = 100
	var rune rune = 2147483647

	var positive uint
	var negative int

	positive = uint(positive64)
	negative = int(negative64)

	// positive8 = positive8 + 1 // 0
	// negative8 = negative8 - 1 // 127

	fmt.Println(positive8, positive)
	fmt.Println(negative8, negative)
	fmt.Println(byte, rune)
}

func decimalType() {
	var decimal32 float32 = 1.1
	var decimal64 float64 = 1.1

	println(decimal32)
	println(decimal64)

	var big32 float32 = 1.123456789
	var big64 float64 = 1.123456789

	fmt.Println(big32) // 1.1234568 (precision loss)
	fmt.Println(big64) // 1.123456789 (full precision)
}

func booleanType() {
	var isExist bool = true

	fmt.Printf("exist: %t\n", isExist)
}

func stringType() {
	var message string = "Hello World"

	fmt.Println(message)
}

func nillType() {
	var message *string = nil

	fmt.Println(message)
}
