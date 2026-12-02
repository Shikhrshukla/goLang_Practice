package main

import (
	"fmt"
)

func main() {

	goto done
	fmt.Println("Hello")
done: // yaha Program seedha label(done) par jump karega.
	fmt.Println("Bye")

	// Rule 1: Variable declation Skip ni kr sakte h : Compilation Error
	a := 10
	// goto skipit
	b := 20
	// skipit:
	c := 30
	fmt.Println(a, b, c)

	// Rule 2: Inner Block me Jump Nahi kar sakte
	d := 50
	// goto skipinner
	if d > 20 {
		// skipinner:
		fmt.Println("Success")
	}

	/* NOTE: Mostly goto tb use krte h jb kuch common code chalana ho function end me / ya fir condition ki wajah se exit hua to
	❌ When not to use goto ❌
	- Loop se bahar nikalne ke liye (use break)
	- Next iteration ke liye (use continue)
	- Function se bahar nikalne ke liye (use return)
	- Nested loops (use labeled break and continue)
	*/

	/*
	   - Go me goto available hai, lekin bahut kam use hota hai.
	   - goto sirf label par jump karta hai.
	   - goto variable declarations ko skip nahi kar sakta.
	   - goto kisi inner block ke andar jump nahi kar sakta.
	   - break, continue aur return ko goto par prefer karo.
	   - Labeled break aur continue nested loops ke liye goto se better hain.
	   - Sirf rare cases me, jab ek common cleanup ya ending logic kai paths se execute karni ho aur doosra clean solution na ho, tab goto code ko readable bana sakta hai.
	   - Go ki standard library me bhi kuch jagah goto use hua hai, lekin ye exception hai, normal practice nahi.
	*/
}
