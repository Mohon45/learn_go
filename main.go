package main

import (
	"fmt"
	"mylearning/myutils"
)

func main() {
	fmt.Println("Learn Go Language!!!")
	fmt.Println("____________________")

	myutils.PrintMessage("Hello World!")

	fmt.Println("____________________")
	var name string = "Md. Mohon"

	var version = "1.0"

	fmt.Println(name)
	fmt.Println(version)

	//int
	var money int = 10000
	fmt.Println(money)

	//float
	var availableMoney float64 =  27.53
	fmt.Println("available money :", availableMoney)

	// boolean

	var isMen bool = true
	fmt.Println("Is Men : ", isMen)

	// Short variable 

	person := "It's Me"
	fmt.Println(person)
}