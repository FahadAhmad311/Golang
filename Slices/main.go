package main

import (
	"fmt"
	"slices"
)

func main() {
	var s []string
	fmt.Println("unit:", s, s == nil, len(s))

	s = make([]string, 3)
	fmt.Println("len:", s, s == nil, len(s))

	s[0] = "a"
	s[1] = "b"
	s[2] = "c"
	fmt.Println("set:", s, s == nil, len(s))

	s = append(s, "d")
	s = append(s, "e", "f")
	c := make([]string, len(s))
	copy(c, s)
	fmt.Println("copy:", c, c == nil, len(c))

	l := s[2:5]
	fmt.Println("sl1:", l)

	l = s[:5]
	fmt.Println("sl2:", l)

	l = s[2:]
	fmt.Println("sl3:", l)

	t := []string{"g", "h", "i"}
	fmt.Println("dcl:", t, t == nil, len(t))

	t2 := []string{"j", "k", "l"}
	if slices.Equal(t, t2) {
		fmt.Println("t and t2 are equal")
	} else {
		fmt.Println("t and t2 are not equal")
	}
}
