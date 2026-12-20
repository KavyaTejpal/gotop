package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	v, err := os.ReadDir("./")
	if err != nil {
		log.Fatal("error")
	}
	x := len(v)
	fmt.Println(v, "\n", x)
}
