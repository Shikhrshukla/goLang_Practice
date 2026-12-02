package main

import "fmt"

func main() {

	var words = []string{
		"hell", "obviously", "psuke", "Unique", "Serendipity",
	}
	for _, word := range words {
		switch char := len(word); char {
		case 1, 2, 3, 4:
			fmt.Println("The word is too Small!")
		case 5: // Case ka khud ka block hota h uske andar decleared variable bahar ni access hote.
			x := len(word)
			fmt.Println("The", word, "has perfect length of", x)
		case 6, 7, 8, 9:
			fallthrough // author said that "fallthrough" ko avoid kro, I needed then redesign the logic
		default:
			fmt.Println("The word is too Big!")
		} // After the case execution, flow bahar aa jata h switch ke
	}
	fmt.Println()

	// Use Labels (loop:) to break the loop in btw, not only "break"
loop:
	for i := 0; i < 10; i++ {
		switch i {
		case 2:
			fmt.Println("This is number 2")
		case 6:
			break loop
		default:
			fmt.Println("This isn't number")
		}
	}

	fmt.Println()

	// (Blank Switch) Jab Saari conditions Ek hi problem Se related ho. Tab Blank switch Use karo wrna If-Else
	for j := -2; j < 12; j++ {
		switch {
		case j%2 == 0:
			fmt.Println("Mul of 2")
		case j == 4:
			fmt.Println("Square of 2")
		case j > 10:
			fmt.Println("Warning")
		}
	}
}

/*
- Go ke switch me parentheses nahi lagte.
- switch ke andar variable declare kar sakte ho (switch x := value; x {}).
- Har case apna alag block hota hai.
- Go me automatic break hota hai, isliye har case ke baad break likhne ki zarurat nahi.
- Multiple values ko comma se likhte hain (case 1,2,3:).
- Empty case legal hai; usme kuch nahi hota.
- fallthrough available hai, lekin generally avoid karna chahiye.
- switch ke andar normal break sirf switch se bahar nikalta hai; agar outer for loop todna ho to labeled break (break loop) use karo.

Blank switch
- switch {} me har case ek boolean condition hoti hai.
- Equality comparisons ke liye normal switch use karo; multiple related boolean conditions ke liye blank switch use karo.
- Agar conditions unrelated hain, to if/else chain zyada suitable hoti hai.
*/
