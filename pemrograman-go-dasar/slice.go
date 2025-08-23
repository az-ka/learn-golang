package learnbasic

import "fmt"

func Slice() {
	basicSlice()
	refrenceSlice()
}

func basicSlice() {
	// Perbedaan slice dan array ada di []
	// Slice tanpa declare angka atau panjang value
	// Kalo Array butuh [1] [2] dst atau [...]
	var fruits = []string{"apple", "grape", "banana", "melon"}
	fmt.Println(fruits[0])
	// ambil data dari mulai index : sampai index sebelum
	fmt.Println(fruits[0:2])
	fmt.Println(fruits[2:])
	fmt.Println(fruits[:2])
	fmt.Println(fruits[:])

	var addFruits = append(fruits, "kiwi")
	fmt.Println(addFruits)

	dst := make([]string, 3)
	src := fruits
	n := copy(dst, src)

	fmt.Println(dst)
	fmt.Println(src)
	fmt.Println(n)
}

func refrenceSlice() {
	fmt.Println("==== ARRAY (COPY) ====")
	arr1 := [2]string{"A", "B"}
	arr2 := arr1
	arr2[0] = "CHANGED"

	fmt.Println("arr1:", arr1)
	fmt.Println("arr2:", arr2)

	fmt.Println("\n==== SLICE (REFERENCE) ====")
	slice1 := []string{"A", "B"}
	slice2 := slice1[:]
	slice2[0] = "CHANGED"

	fmt.Println("slice1:", slice1)
	fmt.Println("slice2:", slice2)
	fmt.Println(len(slice2))
}
