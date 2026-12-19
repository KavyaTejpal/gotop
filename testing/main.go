package main

import (
	"fmt"
)

func main() {
	var x = make(map[int]struct{})
	x[0] = struct{}{}
	fmt.Println(x)
}
