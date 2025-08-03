package learnbasic

import "fmt"

func Condition() {
	ifElseCondition()
	temporaryIfElse()
	switchCase()
}

func ifElseCondition() {
	var value = 89

	if value >= 90 {
		fmt.Println("Excellent")
	} else if value >= 80 {
		fmt.Println("Good")
	} else if value >= 70 {
		fmt.Println("Not Bad")
	} else {
		fmt.Println("Try Harder")
	}
}

func temporaryIfElse() {
	var point = 8840.0

	if percent := point / 100; percent >= 100 {
		fmt.Printf("%.1f%s perfect!\n", percent, "%")
	} else if percent >= 70 {
		fmt.Printf("%.1f%s good\n", percent, "%")
	} else {
		fmt.Printf("%.1f%s not bad\n", percent, "%")
	}

	var value = 10

	if result := value >= 1; result {
		fmt.Println("Yes :", result)
	} else {
		fmt.Println("No :", result)
	}

	var data = []string{"A", "B", "C"}

	if result := data; len(result) > 0 {
		fmt.Println(result)
	} else {
		fmt.Println("No Data")
	}

}

func switchCase() {
	var point = 4

	switch point {
	case 8:
		fmt.Println("Perfect")
	case 7, 6, 5, 4:
		fmt.Println("Awesome")
	default:
		{
			fmt.Println("Not Bad")
			fmt.Println("You Can Be Better")
		}
	}

	var value = 70

	switch true {
	case value >= 90:
		fmt.Println("Lulus Sempurna")
	case value >= 80:
		fmt.Println("Lulus Baik")
	case value >= 70:
		fmt.Println("Lulus")
	default:
		fmt.Println("Tidak Lulus")
	}

	switch {
	case point == 8:
		fmt.Println("perfect")
	case (point < 8) && (point > 3):
		fmt.Println("awesome")
		fallthrough
	case point < 5:
		fmt.Println("you need to learn more")
	default:
		{
			fmt.Println("not bad")
			fmt.Println("you need to learn more")
		}
	}

}
