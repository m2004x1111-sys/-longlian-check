package main

import (
	"fmt"
	version2 "go_study1/version"
)

var age = 12

func main() {
	fmt.Println(version2.Version)
	var name string
	name = "nihjoa"
	fmt.Println(name)

	var name1 string = "nihao"
	fmt.Println(name1)

	name3 := "bendan"
	fmt.Println(name3)
	println(age)

	var a1, a2 = 1, 2
	println(a1, a2)

	const version = "2.1.1"
	fmt.Println(version)

}
