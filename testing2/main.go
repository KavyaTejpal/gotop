package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	f, err := os.Open("/proc/1/status")
	if err != nil {
		panic("something wrong")
	}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if strings.Contains(scanner.Text(), "Name") || strings.Contains(scanner.Text(), "VmRSS") {
			fmt.Println(strings.Fields(scanner.Text())[1])
		}
	}

}
