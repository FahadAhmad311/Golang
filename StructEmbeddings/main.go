package main

import "fmt"

type base struct {
	num int
}

func (b base) describe() string {
	return fmt.Sprintf("Base struct with number: %d", b.num)
}

type container struct {
	base
	str string
}

func main() {
	co := container{
		base: base{
			num: 1,
		},
		str: "some string",
	}
	fmt.Printf("co={%v}, str=%s\n", co.num, co.str)
	fmt.Printf("also num:", co.base.num)
	fmt.Printf("describe:", co.describe())

	type describer interface {
		describe() string
	}

	var d describer = co
	fmt.Printf("describer describe: %s\n", d.describe())
}
