// echo the command line argument, even the first command line arg at index 0
package main

import (
	"os"
	"fmt"
)

func main() {
	var s, sep string
	for i := 0; i < len(os.Args); i++ {
		s += os.Args[i] + sep
		sep = " "
	}
	fmt.Println(s)
}