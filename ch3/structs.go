package main

import (
	"fmt"
)

func main() {

	// This is Typed struct OR (Named struct)
	type smartphone struct {
		name  string
		color string
		price float32
	}
	var apple smartphone = smartphone{
		name:  "Iphone18pro",
		color: "Wine",
		price: 1099.5,
	}
	samsung := smartphone{
		"S26Ultra",
		"Black",
		999.5,
	}
	fmt.Println(apple)
	fmt.Println(samsung)
	fmt.Println(samsung.color)
	samsung.color = "White"
	fmt.Println(samsung)
	var realme smartphone
	fmt.Println("Zero Type:", realme, "\n")

	//
	// This variable is of an anonymous struct type.
	var person struct {
		name   string
		age    int
		gender string
	}
	fmt.Println(person)
	person.name = "Shikhar"
	person.age = 24
	person.gender = "Male"
	fmt.Println(person, "\n")

	//
	// This variable is of an anonymous struct type.
	fruit := struct {
		name  string
		price int
		color string
	}{
		name:  "Apple",
		price: 30,
		color: "Red",
	}
	fmt.Println(fruit, "\n")

	//
	// Comparing an anonymous struct type variable with a defined struct type variable
	// (Comparision is possible, but 2 agar named structs me sb same h sirf dono structs ke names different h to compare ni hoga)
	type Sample1 struct {
		name    string
		age     int
		isValid bool
	}
	var A Sample1 = Sample1{
		name:    "Hello",
		age:     10,
		isValid: false,
	}
	var B struct {
		name    string
		age     int
		isValid bool
	}
	fmt.Println("A:", A)
	fmt.Println("B:", B)
	fmt.Println(A == B)
	B = A // Direct Assignment
	fmt.Println("B:", B, "\n")

	type Type1 struct {
		name string
		age  int
	}
	type Type2 struct {
		name string
		age  int
	}
	one := Type1{
		name: "ABC",
		age:  99,
	}
	fmt.Println(one)
	var text Type2 = Type2(one) // Type Conversion
	// text := Type2(one)
	fmt.Println(text)
}

// 1. Struct = Different data types ko ek saath store karne ke liye custom type.
// Example: Person me name, age, city.

// 2. Named struct banane ke liye:
// type Person struct { ... }
// Iske baad Person type se jitne chahe variables bana sakte ho.

// 3. Struct variable banane ke 2 common ways:
// var p Person
// p := Person{}

// 4. Struct ki har field ki default (zero) value hoti hai.
// int -> 0
// string -> ""
// bool -> false

// 5. Struct initialize karne ke 2 tarike:
// Positional: Person{"Aman", 20}
// Named: Person{name: "Aman", age: 20}
// Named initialization zyada readable aur recommended hai.

// 6. Anonymous Struct:
// struct { ... }
// Iska koi naam (type) nahi hota.
// Mostly temporary data ya one-time use ke liye use hota hai.

// 7. Struct comparison (==):
// Sirf tab possible hai jab:
// - Sab fields comparable hon.
// - Types compatible hon.
// (Named ↔ Anonymous identical struct compare ho sakte hain.)

// 8. Struct ke andar almost kuch bhi rakh sakte ho:
// int, string, slice, map, pointer, function, dusra struct, etc.

// 9. Struct ki fields dot (.) operator se access hoti hain.
// p.name
// p.age

// 10. Struct ek Value Type hai.
// Assignment ya function me pass karne par copy banti hai.
// Original ko modify karna ho to pointer (*Person) use karo.