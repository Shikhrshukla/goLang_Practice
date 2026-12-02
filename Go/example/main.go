package main
import "fmt"

func main(){
    var a int = 33;                     // using "var" with "datatype"

    var b = 22                          // using "var" only

    c := 5                              // using "volorus" operator (direct method)

    const d = 3.14                      // using "const"

    x, y := "Go", 1.18                  // multiple initialization using "volorus" operator

    fmt.Printf("\n%d, %d, ", a, b)
    fmt.Printf("\n%d, %.2f,", c, d)
    fmt.Printf("\n%s, %.2f, \n", x, y)

    const (                              // using "const" with multiple values
        g=9
        h=66
    )
    fmt.Println(g, " ", h)

    const(                               // using "iota" for initialization with "0"
        m = iota
        n
        o
    )
    fmt.Println(m, " ", n, " ", o)


    type Age int                        // using "type" for making my own datatype ["Age" ---> "int"]
    var umar Age = 24
    fmt.Println(umar)
}