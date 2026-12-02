package main

import (
	"fmt"
)

func main() {

	// English is only having 1 byte chars, rest hindi/chinese/emoji has 2-4 byte of chars
	var a1 string = "Namak" // 1 byte chars
	fmt.Println([]byte(a1))
	var a2 string = "नमक" // 2-4 byte chars
	fmt.Println([]byte(a2))
	var a3 string = "🧂" // 2-4 byte char
	fmt.Println([]byte(a3))

	// This method will give ASCII value not the char
	var b string = "Bread"
	fmt.Print("\n", b[1], "\n")

	// the len() function return the number of bytes, not the number of chars
	c1 := "Mango"
	fmt.Print("\n", len(c1), "\n")
	c2 := "आम"
	fmt.Println(len(c2))
	c3 := "🥭"
	fmt.Println(len(c3))

	// Slicing with Strings
	var d string = "Angry" // Here every char is of 1 byte
	d1 := d[2:]
	d2 := d[:3]
	d3 := d[1:]
	fmt.Print("\n", d1, "\n")
	fmt.Println(d2)
	fmt.Println(d3)
	d4 := "Mango🥭" // Here it took 1 byte from emoji, rather than the 4 bytes
	fmt.Println(d4[2:6])

	// Rune to String (Type conversion)
	var e rune = 'K'
	var f = string(e)
	fmt.Print("\n", e, "\n") // rune literal 'K' has Unicode code point value of 75 in decimal
	fmt.Println(f)           // after conversion
	
	// Byte to String (Type conversion)
	var g byte = 65
	var h = string(g)
	fmt.Print("\n",g, "\n") // 65 Unicode code point value is for 'A' rune literal
	fmt.Println(h)           // after conversion

	// String to Byte Slice
	var i string = "Human🧑"
	fmt.Print("\n",[]byte(i), "\n")

	// String to Rune Slice
	var j string = "Cake🎂"
	fmt.Print("\n",[]rune(j), "\n")

	// []byte vs []rune
	var k string = "🍓"
	fmt.Print("\n","Strawberry for byte:",[]byte(k), "\n") // It's telling that 🍓 took 4 bytes to store in the memory
	fmt.Println("Strawberry for rune:",[]rune(k)) // It's telling about the unique Unicode Number for 🍓 
	
}

// 1. String actually bytes ka sequence hoti hai, runes ka nahi.
// String = Collection of bytes

// 2. int ko string(x) karne se number string nahi banta, us Unicode code point ka character banta hai.
// string(65) = "A", NOT "65"

// 3. String indexing (s[i]) character nahi, ek byte return karti hai.
// s[i] => byte

// 4. String slicing bhi bytes ke basis par hoti hai, characters ke basis par nahi.
// s[start:end] => byte slice of string

// 5. English characters mostly 1 byte hote hain, lekin Hindi/Emoji 2–4 bytes le sakte hain.
// English = 1 byte | Unicode/Emoji = 2–4 bytes

// 6. len(string) characters nahi, total bytes count karta hai.
// len("Hello 🌞") = 10 (bytes), not 7 (characters)

// 7. Unicode strings par direct indexing/slicing avoid karo, warna invalid characters mil sakte hain.
// Unicode + indexing = Unsafe

// 8. Rune ek Unicode code point represent karta hai, byte sirf 8-bit value hoti hai.
// rune = Unicode character | byte = 8-bit value

// 9. []byte conversion data/network/files ke liye common hai, []rune Unicode processing ke liye.
// []byte => Raw bytes | []rune => Unicode characters

// 10. Go ki library aur for-range UTF-8 encoded strings assume karte hain.
// Go strings are generally treated as UTF-8