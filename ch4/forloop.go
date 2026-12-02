package main

import (
	"fmt"
)

func main() {

	// for loop using continue
	for i := 1; i < 100; i++ {
		if i == 27 {
			continue
		}
		if i%9 == 0 {
			fmt.Print(i, " ")
		}
	}

	// for condition loop (similar to while loop)
	j := 1
	fmt.Println()
	for j < 10 {
		fmt.Print(j, " ")
		j++
	}

	// for infinite loop
	k := 1
	fmt.Println()
	for {
		fmt.Println("Hello")
		if k == 5 {
			break
		}
		k++
	}

	// for-range loop - scenario 1
	var myslice = []int{10, 20, 30, 40, 50}
	// for index/key, value := range collection {}
	for index, value := range myslice {
		fmt.Println(index, value)
	}
	for key := range myslice { // sirf key ka example h mapSet using bool
		fmt.Println(key)
	}
	for _, value := range myslice {
		fmt.Println(value)
	}

	// for-range loop - scenario 2
	var sample = map[string]int{
		"Kiwi":       5,
		"mango":      20,
		"banana":     12,
		"strawberry": 15}
	for key, value := range sample {
		fmt.Println(key, value)
	} // NOTE: The order will become random after going through the for-range loop
	fmt.Println(sample) // normally print krne pr order sahi aata h, it is used in debugging

	// for-range loop - scenario 3
	var books = []string{
		"chap1🙏!!", "chap2", // use bytes not chars
	}
	for _, book := range books {
		fmt.Println(book)
		for i, v := range book {
			fmt.Println(i, v, string(v))
		} // using for-range with String can give the UNICODE value not the char, as 'v' iterates through the Bytes
	}

	// for-range loop - scenario 4
	var vals = []int{1, 2, 3, 4, 5}
	for _, v := range vals {
		v *= 2
	} // for-range me value (v) ek copy hoti h original dataset ki
	fmt.Println(vals)
	for i := range vals {
		vals[i] *= 2
	}
	fmt.Println(vals)

	// NOTE: for-range loop me 'break' and 'continue' use kr sakte h
	// Using Labels
	var words = []string{
		"helloboy",
		"carbon",
	}
outer:
	for _, word := range words {
		for i, char := range word {
			fmt.Println(i, char, string(char))
			if char == 'o' {
				continue outer
			}
		}
		fmt.Println()
	}
}

// String me for-range he use kro, ye string ko rune ki tarah padhta h but normal for loop string ko bytes ki tarah padhta h

/*
- for hi Go ka eklauta loop keyword hai.
- for ke 4 forms hote hain: Complete for, Condition-only for, Infinite for, aur for-range.
- Complete for me order hota hai: Initialization → Condition → Body → Increment.
- break loop ko turant khatam karta hai.
- continue current iteration ka baaki code skip karke next iteration start kar deta hai.
- Go me do-while loop nahi hota; uski jagah for { ... if !condition { break } } use kiya jata hai.
- for-range Arrays, Slices, Maps, Strings aur Channels (later) ke saath use hota hai.
- Slice/Array/String me pehla variable index, doosra value hota hai.
- Map me pehla variable key, doosra value hota hai.
- Agar index ya key nahi chahiye to _ (blank identifier) use karo.
- Agar sirf key chahiye to for k := range map likh sakte ho.
- Map ka iteration order kabhi guaranteed nahi hota; har run ya iteration me alag ho sakta hai.
- fmt.Println(map) debugging ke liye keys ko sorted order me dikhata hai, lekin for-range random order me iterate karta hai.
- String par for-range bytes nahi, runes (Unicode characters) iterate karta hai.
- for-range ka value variable original data ki copy hota hai, isliye usme change karne se original slice/array modify nahi hota.
- Original element change karna ho to index use karke slice[i] = ... modify karo.
- By default, break aur continue nearest (inner) loop par apply hote hain.
- Agar outer loop ko break ya continue karna ho, to label use karo (outer: + continue outer / break outer).
- bels Go me bahut kam use hote hain; mostly nested loops ke liye.
- Arrays, Slices, Maps, Strings aur Channels ke liye for-range first choice hai.
- Strings par hamesha for-range use karo, kyunki ye runes (Unicode) ko sahi handle karta hai.
- Agar specific index range (jaise second se second-last element) iterate karni ho, to normal for for-range se zyada readable hota hai.
- Condition-only for Go ka while replacement hai.
- Infinite for (for {}) ke andar almost hamesha break ya return hona chahiye, warna program kabhi terminate nahi hoga.
*/
