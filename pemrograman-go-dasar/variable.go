package variable

import "fmt"

func LearnVariable() {
	variableWithType()
	variableWithoutType()
	variableMultiple()
	variableUnderscore()
	variableKeywordNew()
}

func variableWithType() {
	var (
		firstName string = "Azkia"
		lastName  string = "Jofan"
		age       int8   = 20
	)
	var codeName string

	fullName := fmt.Sprintf("%s %s", firstName, lastName)
	codeName = "Jojo"

	fmt.Printf("Hallo %s umur %d code name %s\n", fullName, age, codeName)
}

func variableWithoutType() {
	var bookName = "The Great Gatsby"
	bookPrice := 100000

	fmt.Println("Book name: ", bookName)
	fmt.Println("Book price: ", bookPrice)
}

func variableMultiple() {
	var first, second, third string = "first", "second", "third"

	fmt.Println(first, second, third)

	var fourth, fifth, sixth int
	fourth, fifth, sixth = 4, 5, 6

	fmt.Println(fourth, fifth, sixth)

	seventh, eighth, isNinth := 7, "eighth", true

	fmt.Println(seventh, eighth, isNinth)
}

func variableUnderscore() {
	_ = "Hello"
	_, hello := "Hello", "World"

	fmt.Println(hello)
}

func variableKeywordNew() {
	name := new(string)

	fmt.Println(name)
	fmt.Println(*name)
}
