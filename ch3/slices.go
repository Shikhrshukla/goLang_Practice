package main

import (
	"fmt"
	"slices"
)

func main() {

	var a []int
	fmt.Println(a)
	// a[13] = 11                      // ye ni kr sakte

	var b = []int{10, 20, 30}
	fmt.Println(b)

	var c = make([]int, 3)
	c[2] = 22
	fmt.Println(c)

	var d = []int{1, 4, 6, 5: 23, 44, 10, 10: 22, 90, 88}
	fmt.Println(d)

	var m = []int{10, 20, 30}
	var n = []int{10, 20, 30, 40}
	var o = []int{10, 20, 30}
	// fmt.Println(m==o)							// NA in slices
	fmt.Println(m == nil)
	fmt.Println(slices.Equal(m, o)) // use slices.Equal()
	fmt.Println(slices.Equal(m, n))

	var l = len(d)
	fmt.Println("Length:", l)

	var x [2][2]int
	fmt.Println(x)

	var y []int
	y = append(y, 40, 70, 90, 110)
	fmt.Println("Appended y:", y)

	fmt.Println("Appended d-o:", append(d, o...)) // append 2 slices

	var s []int
	fmt.Println(s, len(s), cap(s))
	s = append(s, 11)
	fmt.Println(s, len(s), cap(s))
	s = append(s, 22)
	fmt.Println(s, len(s), cap(s))
	s = append(s, 33)
	fmt.Println(s, len(s), cap(s))
	s = append(s, 44)
	fmt.Println(s, len(s), cap(s))
	s = append(s, 55) // yaha pr backing arry bama h double cap ka
	fmt.Println(s, len(s), cap(s))

	var t = make([]int, 5, 8) // when you know the capacity you need us make()
	fmt.Println(t)
	t[0] = 11
	t[2] = 31
	t[4] = 51
	fmt.Println(t)
	clear(t) // to clear the values
	fmt.Println(t)

	// Slicing of Slices
	var z = []string{"a", "b", "c", "d", "e", "f"}
	fmt.Println(z)

	var z1 = z[:3:4] // full slicing expression [start:end:max]
	fmt.Println(z1)

	z[1] = "z"
	fmt.Println(z1)
	fmt.Println(z)

	z1 = append(z1, "x")
	fmt.Println(z1)
	fmt.Println(z)

	// copy(src, des) ===> it return the number of elements copied
	var v = []int{6, 7, 8, 9, 10}
	fmt.Print("\n", v)
	var w = make([]int, 5)
	fmt.Print("\n", w)
	var new_v = copy(w, v)
	fmt.Print("\n", "w:", w, "  total elem copied:", new_v)

	// Slice to Array conversion using type conversion (No memory sharing) --> (copy will create)
	var xSlice = []int{111, 222, 333, 444, 555}
	fmt.Println("\n\nSlice:", xSlice)
	var xArray = [4]int(xSlice) // Type Conversion to Array
	fmt.Println("Slice to Array:", xArray)
	var xSmallArray = [2]int(xSlice) // Type Conversion to Array
	fmt.Println("Slice to Array:", xSmallArray)
	xArray[0] = 1000 // NOTE: Is conversion me memory share ni hoti, it will not change the parent Slice
	fmt.Println("\nSlice:", xSlice)
	fmt.Println("Slice to Array:", xArray)

	// Slice to Array using pointer (Memory will share) --> (No copy will create)
	var ySlice = []int{111, 222, 333, 444, 555}
	fmt.Println("\nySlice:", ySlice)
	var yArray = (*[5]int)(ySlice) // using pointer
	fmt.Println("yArray:", yArray)
	ySlice[0] = 69 // memory is sharing
	fmt.Println("Slice:", ySlice)
	fmt.Println("yArray:", yArray)

}
