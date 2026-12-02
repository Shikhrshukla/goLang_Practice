package main

import (
	"fmt"
	"os"
)

func Hello(name string) string {
	return "Hello World!"
}

func main() {

	// Default Statements
	fmt.Print("Hello ")
	fmt.Println("Hello", "World")
	fmt.Printf("Age: %d\n", 22)

	// Return Strings
	s1 := fmt.Sprint("Hello ")
	s2 := fmt.Sprintln("Hello", "World")
	s3 := fmt.Sprintf("Pi: %.2f", 22.14)
	fmt.Println(s1, s2, s3)

	// Write to a File or Writer
	file, _ := os.Create("sample.txt")
	fmt.Fprint(file, "Hello World")
	fmt.Fprintln(file, "World")
	fmt.Fprintf(file, "Age: %d", 22)

	// Take input form terminal
	var name string
	fmt.Scan(&name)
	var age int
	fmt.Scanln(&age)
	var pi float32
	fmt.Scanf("Pi: %f", &pi)

	// Input from String
	var a, b int
	fmt.Sscan("10 20", &a, &b)
	fmt.Sscanln("30 40", &a, &b)
	fmt.Sscanf("50-60", "%d-%d", &a, &b)

	// Input from a File
	myFile, _ := os.Open("data.txt")
	var x, y int
	fmt.Fscan(myFile, &x, &y)
	fmt.Fscanln(myFile, &x, &y)
	fmt.Fscanf(myFile, "%d-%d", &x, &y)

	// Create Error
	err := fmt.Errorf("Invalid value: %d", 10)
	fmt.Println(err)

	// Byte Slice
	s := []byte("Hello ")
	s = fmt.Append(s, "World")
	s = fmt.Appendf(s, " %d", 2026)
	s = fmt.Appendln(s, "Done")
	fmt.Println(s)
}
