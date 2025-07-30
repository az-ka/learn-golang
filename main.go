package main

import "fmt"

func main() {
	fmt.Println("Hello World")

	var firstName string
	var lastName string
	manifestTyping := "manifest typing"

	firstName = "Az"
	lastName = "Ka"

	fmt.Println("Hallo", firstName+lastName)
	fmt.Printf("Hallow %s %s \n", firstName, lastName)
	fmt.Println("Ini namaanya : " + manifestTyping)

	var mul, ti, vari, able string
	mul, ti, vari, able = "Mul", "Ti", "Vari", "Able"

	le, bih, ring, kas := "Le", "Bih", "Ring", "kas"

	fmt.Println(mul, ti, vari, able)
	fmt.Println(le, bih, ring, kas)

	slice := []string{"a", "b", "c"}

	for _, v := range slice {
		fmt.Println(v)
	}

	for i := range slice {
		fmt.Println(i)
	}

	priceDollar := 10
	priceIdr := toIdr(priceDollar)
	fmt.Printf("Harga dollar %d dan harga rupiah %d", priceDollar, priceIdr)
}

func toIdr(price int) int {
	return price * 16000
}
