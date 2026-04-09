// this file printss the os.Args command line arguments with its corresponding indices
package main

import (
	"os"
	"fmt"
)

func main()  {
	for i, arg := range os.Args[0:] {
		fmt.Printf("only index %d ::::::::::, %s \n", i, arg)
	}
}