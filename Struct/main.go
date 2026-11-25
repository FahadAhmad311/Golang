package main

import (
	"fmt"
)

type Person struct {
	Name string
	Age  int
}

func newPeron(name string) *Person {
	p := Person{Name: name}
	p.Age = 25
	return &p
}

func main() {
	p1 := Person{Name: "Alice", Age: 30}
	fmt.Println(Person{"Bob", 20})
	fmt.Println(p1)

	fmt.Println(&Person{Name: "Ann", Age: 33})
	fmt.Println(newPeron("Jon"))

	s := Person{Name: "Sean", Age: 50}
	fmt.Println(s.Name)

	s.Age = 51
	fmt.Println(s)

	sp := &s
	sp.Age = 52
	fmt.Println(sp.Age)

}
