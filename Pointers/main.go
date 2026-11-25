package main

import (
	"fmt"
)

func zeroValue(val int) {
	val = 0
}

func zeroPointer(ptr *int) {
	*ptr = 0
}

func main() {
	i := 1
	fmt.Println("initial:", i)

	zeroValue(i)
	fmt.Println("zeroValue:", i)

	zeroPointer(&i)
	fmt.Println("zeroPointer:", i)

	fmt.Println("pointer:", &i)

	p := new(42)
	fmt.Println("Value at p:", *p)

	zeroPointer(p)
	fmt.Println("zeroPointer:", *p)
}
