package main

import (
	"fmt"
	"math/rand"
)

func main() {
	var n int = rand.Intn(10)
	fmt.Println(n)
	if n == 0 {
		fmt.Println("This is too small.")
	} else if n > 5 {
		fmt.Println("This is too Big.")
	} else {
		fmt.Println("This is good.")
	}

	if m := rand.Intn(50); m >= 21 { // Ye Go ka standard style hai
		fmt.Println("You are Eligible!")
	} else if m < 21 {
		fmt.Println("You are Not Eligible!")
	} else {
		fmt.Println("You are Useless!")
	}
}

/*
- Go ke if me parentheses () nahi lagte.
- if variable := value; condition {} syntax sirf Go ka special feature hai.
- if ke andar declare hua variable sirf if, else if aur else block tak hi available hota hai.
- if ke baad us variable ko use karoge to undefined compilation error aayega.
*/
