package learnbasic

import "fmt"

func Loop() {
	basic()
	condition()
	withoutArgument()
	withRange()
	breakAndContinue()
	loopSpider()
	label()
}

func basic() {
	for i := 0; i < 5; i++ {
		fmt.Println("Angka ke: ", i)
	}
}

func condition() {
	i := 5

	for i < 10 {
		fmt.Println("Angka ke: ", i)
		i++
	}
}

func withoutArgument() {
	i := 10

	for {
		fmt.Println("Angka ke: ", i)

		i++

		if i > 15 {
			break
		}
	}
}

func withRange() {
	abjad := "abcde"

	for i, v := range abjad {
		fmt.Println("Abjad ke: ", i, "Huruf: ", string(v))
	}

	number := [5]int{11, 12, 13, 14, 15}

	for _, v := range number {
		fmt.Println("Angka ke: ", v)
	}

	for i := range 5 {
		fmt.Println(i)
	}
}

func breakAndContinue() {
	for i := 15; i < 25; i++ {
		if i%2 == 1 {
			continue
		}

		if i > 22 {
			break
		}

		fmt.Printf("%d %% 2 = %d \n", i, i%2)
	}
}

func loopSpider() {
	for i := 0; i < 5; i++ {
		for i := 0; i < 5; i++ {
			fmt.Print(i, " ")
		}

		fmt.Println()
	}
}

func label() {
	for a := 0; a < 2; a++ {
	outerLoop:
		for b := 0; b < 2; b++ { // Loop 2 (label di sini)
			for c := 0; c < 2; c++ { // Loop 3
				for d := 0; d < 2; d++ { // Loop 4
					if d == 1 {
						break outerLoop // keluar dari loop 2, 3, dan 4 sekaligus
					}
					fmt.Println(a, b, c, d)
				}
			}
		}
	}
}
