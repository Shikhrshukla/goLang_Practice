package main

import (
	"fmt"
	"maps"
)

func main() {

	// Declearing nil map, using len(), and comparing the nil with nil map
	var a map[string]int
	fmt.Println(a)
	fmt.Println(len(a))
	fmt.Println(a == nil)

	// Empty map literal banana (ye nil nahi hota, isme read/write dono kar sakte hain)
	var b = map[string]int{}
	fmt.Println(b)
	fmt.Println(b)

	// Empty string map banana aur uski length check karna
	c := map[string]string{}
	fmt.Println(c)
	fmt.Println(len(c))

	// make() se map banana aur initial capacity dena
	var d = make(map[string][]int, 10)
	fmt.Println(d)
	fmt.Println(len(d))

	// Map ko direct key-value pairs ke saath initialize karna
	var e = map[string]int{
		"Shikhar": 65,
		"Harsh":   33,
	}
	fmt.Println(e)

	// Map ki value me slice store karna aur usko access karna
	var f = map[string][]string{
		"Shikhar": {"Shukla", "DevOps"},
		"Harsh":   {"Shukla", "DevOps", "Cloud"},
	}
	fmt.Println(f)
	fmt.Println(len(f))
	fmt.Println(f["Harsh"])

	// Map me values add karna aur existing key ki value update karna
	var g = map[string]bool{}
	g["Apple"] = true
	g["Burger"] = false
	g["Burger"] = true // Updation
	fmt.Println(g)
	fmt.Println(len(g))

	// Comma OK Idiom - check karna ki key map me present hai ya nahi
	var h = map[string]int{
		"Ayush":    34,
		"Abhishek": 45,
		"Rajat":    89,
	}
	fmt.Println(h)
	var i, ok = h["Yug"] // agar map me key ni h then it will return false to 'ok', it is used to make the program non-panic
	fmt.Println(i, ok)
	var j, okk = h["Ayush"]
	fmt.Println(j, okk)

	// Existing map me nayi key add karna aur delete() se key remove karna
	h["Vikram"] = 88
	fmt.Println(h)
	delete(h, "Ayush")
	fmt.Println(h)

	// clear() function se map ki saari entries remove karna
	fmt.Println(g)
	clear(g)
	fmt.Println(g)

	// maps.Equal() se do maps ko compare karna ki dono same hain ya nahi
	var m = map[int]string{
		200: "Success",
		503: "Server Issue",
		404: "Not Found",
	}
	var n = map[int]string{
		404: "Not Found",
		503: "Server Issue",
	}
	fmt.Println(maps.Equal(m, n))

	// Slice ki values ko map me store karke Set ki tarah use karna (duplicate keys automatically remove ho jaati hain)
	var vals = []int{23, 10, 7, 65, 18, 11, 19, 7, 7, 10, 18}
	var intSet = map[int]bool{}
	for _, v := range vals {
		intSet[v] = true
	}
	fmt.Println(intSet)

}

// 1. Map = Key -> Value store karta hai (jaise Name -> Marks)

// 2. Syntax: map[keyType]valueType
// Example: map[string]int

// 3. var se map banega to by default nil hoga
// var m map[string]int

// 4. Nil map me read ✔️ kar sakte ho, write ❌ nahi (panic aayega)

// 5. Empty map banane ke liye:
// m := map[string]int{}  ya  make(map[string]int)

// 6. Empty map aur nil map same nahi hote.
// Empty map me read + write dono possible hain.

// 7. make(map[T]V, size) initial capacity ke liye use hota hai.
// len fir bhi 0 hi hoti hai jab tak data insert na ho.

// 8. len(map) = total key-value pairs count

// 9. Map automatically grow hota hai, manually resize nahi karna padta.

// 10. Map ki key sirf comparable type ho sakti hai.
// Valid: int, string, bool
// Invalid: slice, map

// 11. Slice = Ordered data
// Map = Fast lookup using key

// 12. Missing key read karne par zero value return hoti hai.
// int -> 0, bool -> false, string -> ""

// 13. Map key par := use nahi kar sakte.
// Correct: m["A"] = 10

// 14. Comma OK Idiom:
// value, ok := m[key]
// ok=true => key present
// ok=false => key absent

// 15. delete(m, key) se key remove hoti hai.
// Missing key delete karne par koi error nahi aata.

// 16. clear(m) se pura map empty ho jata hai.
// len(map) = 0

// 17. Do maps ko == se compare nahi kar sakte.
// Go 1.21+: maps.Equal(m1, m2)

// 18. Map duplicate keys allow nahi karta.
// Same key dubara insert karoge to value overwrite hogi.

// 19. Go me built-in Set nahi hai.
// Set banane ke liye map[T]bool use karte hain.

// 20. map[int]bool beginners ke liye best hai.
// map[int]struct{} memory bachata hai, but code thoda complex ho jata hai.
