package main

import "fmt"

func main() {
	fmt.Println("bendan", "huaidna")
	fmt.Printf("%s kureha,iekuburu\n", "本妈")
	fmt.Printf("%s kureha,iekuburu\n", "本妈")
	fmt.Printf("%d kureha,iekuburu\n", 2)

	fmt.Printf("%v kureha,iekuburu\n", 1)
	fmt.Printf("%#v\n", "")
	var f = fmt.Sprintf("%s kureha,iekuburu\n", "本妈")
	fmt.Println(f)

}
