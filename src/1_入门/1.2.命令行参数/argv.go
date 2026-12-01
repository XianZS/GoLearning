package main

import (
	"fmt"
	"os"
)

func main() {
	var s, sep string
	for i := 1; i < len(os.Args); i++ {
		s += sep + os.Args[i]
		sep = " "
	}
	fmt.Println(s)
	var strs = os.Args
	var index = 0
	for {
		if index >= len(strs) {
			break
		} else {
			fmt.Println(strs[index])
			index += 1
		}
	}
	fmt.Println(index)
}
