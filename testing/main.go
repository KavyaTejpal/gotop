package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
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
	scanner := bufio.NewScanner(f)
	defer f.Close()
	line := ""
	for scanner.Scan() {
		line += scanner.Text()
	}
	enteries, err := os.ReadDir("/proc")
	fmt.Printf("%v            \n", line)
	procs := []string{}
	for _, val := range enteries {
		name := val.Name()
		if _, err = strconv.Atoi(name); err == nil {
			procs = append(procs, name)
		}
	}
	fmt.Println(procs)
	for _, value := range procs {
		path := filepath.Join("/proc", value, "comm")
		f, err := os.Open(path)
		check(err)
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			x := scanner.Text()
			println(x, "\n")
		}
		defer f.Close()
	}

}
