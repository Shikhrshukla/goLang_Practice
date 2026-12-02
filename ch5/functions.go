package main

import "fmt"

func main() {

	myinfo(info{
		name: "Shikhar", age: 24,
	})

	fmt.Println(multiple("harsh", 2, 3))

	manyreturns(true, 1, 3, 8, 2)

	myFuncVariable = conv                       // Function Type Variables
	var myFuncVar int = myFuncVariable("Hello") // Function Type Variables
	fmt.Println(myFuncVar)

	// Function in Map as Key:Value
	op := "+"
	opFunc := opMap[op]
	fmt.Println("Using Map with Fucntion:", opFunc(2, 5))

	hidden(80) // Anonymous Functions

	// Immediately Calling Anonymous Function (mostly used in defer & goroutines)
	func(i int) {
		fmt.Println(i)
	}(5)

	// High Order Function (return degree as a function)
	degree := firstDegree(6)
	answer := degree(6)
	fmt.Println(answer)
}

//
// Normal Functions
func bignum(num1, num2 int) int { // NOTE: Agar do ya usse zyada parameters ka type same ho to baar baar type likhne ki zarurat nahi.
	if num1 > num2 {
		return num1
	} else {
		return num2
	}
}

//
// Function as Named and Optional Parameters using struct here (python has this feature)
type info struct {
	name   string
	age    int
	gender string
}

func myinfo(in info) {
	fmt.Println(in.name)
	fmt.Println(in.age)
	fmt.Println(in.gender)
}

//
// Variadic Parameters
func multiple(name string, vals ...int) int {
	fmt.Println("Name:", name)
	x := 1
	for _, v := range vals { // vals is a int slice
		x *= v
	}
	return x
}

//
// Multiple Values can be returned by Go Function
func manyreturns(isOk bool, vars ...int) (int, int, error) { // Error hamesha last return value hoti hai.
	var x int = vars[0] / vars[1]
	return vars[0],
		x,
		nil
}

//
// Multiple Named Return Values can be returned by Go Function
func manyreturns2(isOk bool, vars ...int) (a int, b int, e error) { // already function ke andar variables ban gaye with their zero values, ab unhe manually declare karne ki zarurat nahi.
	a = vars[0] / vars[1]
	b = a + 1
	return // Naked Return bolte h isko manyreturns2 me, but dont use it for better readability
}

//
// Function Type Variables (ye var func string lega aur int dega)
var myFuncVariable func(string) int //
func conv(name string) int { // mai func name ni call kr rha balki var name call kr rha
	var x int = len(name)
	return x
}

//
// Function in Map as Key:Value
func add(a, b int) int {
	x := a + b
	return x
}
func subs(a, b int) int {
	x := a - b
	return x
} //
var opMap = map[string]func(int, int) int{
	"+": add,
	"-": subs,
}

//
// Anonymous Function at package level (Normal function ko change nahi kar sakte, lekin anonymous function variable hai.)
var hidden = func(j int) {
	fmt.Println("Yes I'm Anonymous Function :", j)
}

//
// High Order Function (which take parameter and return a funtion)
func firstDegree(valOne int) func(int) int {
	return func(valTwo int) int {
		return valOne * valTwo
	}
}