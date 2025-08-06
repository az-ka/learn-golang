package learnbasic

import "fmt"

func Array() {
	arrayBasic()
	initializationArray()
	multiDimensions()
	forArray()
	arrayMake()
}

func arrayBasic() {
	var names [3]string

	names[0] = "Monkey"
	names[1] = "D"
	names[2] = "Luffy"

	fmt.Println(names)
}

func initializationArray() {
	var names [4]string = [4]string{"jhon", "doe", "jono", "yui"}
	var fruits [3]string = [3]string{
		"apple",
		"banana",
		"wine",
	}
	var numbers = [...]int{
		1,
		2,
		3,
		4,
	}

	fmt.Println(names)
	fmt.Println("Jumlah nya ada ", len(names))
	fmt.Println(fruits)
	fmt.Println(numbers)
}

func multiDimensions() {
	var matrix1 [2][3]int = [2][3]int{
		[3]int{1, 2, 3},
		[3]int{4, 5, 6},
	}

	var matrix2 [2][3]int = [2][3]int{
		{1, 2, 3},
		{4, 5, 6},
	}

	var students [3][4]string = [3][4]string{
		{"Budi", "Matematika", "85", "A"},
		{"Ani", "Fisika", "94", "A+"},
		{"Chandra", "Kimia", "79", "B"},
	}

	fmt.Println(matrix1)
	fmt.Println(matrix2)
	fmt.Println(students)
}

func forArray() {
	var fruits [3]string = [3]string{
		"apple",
		"banana",
		"wine",
	}

	for i := 0; i < len(fruits); i++ {
		fmt.Println(fruits[i])
	}

	for i, fruit := range fruits {
		fmt.Printf("%d. %s \n", i+1, fruit)
	}

	for _, fruit := range fruits {
		fmt.Println("Nama Buah:", fruit)
	}
}

func arrayMake() {
	var fruits = make([]string, 2)

	fruits[0] = "apple"
	fruits[1] = "Any"

	fmt.Println(fruits)
}
