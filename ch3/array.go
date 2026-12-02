package main

import (
	"fmt"
)

func main() {

	var x [3]int // zero-value 1st and 2nd ki 0 h
	x[2] = 33
	fmt.Printf("%d %d %d\n", x[0], x[1], x[2])

	var y = [3]int{10, 20, 30} //Agar shuru me hi values deni ho to
	fmt.Printf("%d", y[1])

	var z = [12]int{1, 5: 4, 6, 10: 100, 15} // jb beeche me kaafi zeros use krne hoote h
	// 5th index pr 4 value && 10th index pr 100 value
	fmt.Printf("\n%d", z)

	var a = [...]int{1, 2, 3, 4, 5} //Agar length count nahi karni ho to
	fmt.Printf("\n%d\n", a)

	var p = [3]int{11, 12, 13} //Go me arrays ko directly compare kar sakte hain.
	var q = [...]int{11, 12, 13}
	fmt.Println(p == q)

	var b [2][2]int //2D 3D array bhi bana sakte ho
	fmt.Println(b)

	fmt.Println("Length: ", len(z)) //using of len() function

	// Go programmers arrays se zyada slices use karte hain.
	//Reason:
	// Size flexible hota hai.
	// Functions me easily pass ho jate hain.
	// Runtime par grow/shrink ho sakte hain.
	// Bahut convenient hote hain.

	// Array to Slice conversion using [:] (Memory sharing is there)
	var xArray = [4]int{11, 22, 33, 44}
	fmt.Println("Array: ", xArray)
	var xSlice = xArray[:]
	var ySlice = xArray[2:]
	xSlice = append(xSlice, 55) // NOTE: isme memory share hoti h, array to slice me, it will change the parent array itself
	fmt.Println("Array to xSlice: ", xSlice)
	fmt.Println("Array to ySlice: ", ySlice)
}
