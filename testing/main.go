package main

import (
	"bufio"
	"fmt"
	"os"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	dat, err := os.ReadFile("/proc/uptime")
	check(err)
	fmt.Print(string(dat))

	f, err := os.Open("/proc/uptime")
	scanner := bufio.NewReader(f)
	line, err := scanner.ReadString(' ')
	enteries, err := os.ReadDir("/proc")
	fmt.Printf("%v\n%v\n", line, enteries)

}
