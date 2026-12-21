package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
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
	for _, value := range procs {
		path := filepath.Join("/proc", value, "status")
		f, err := os.Open(path)
		check(err)
		scanner := bufio.NewScanner(f)
		var pname, rval string
		for scanner.Scan() {
			if val := scanner.Text(); strings.Contains(val, "Name") {
				pname = strings.Fields(val)[1]
			} else if val := scanner.Text(); strings.Contains(val, "VmRSS") {
				rval = strings.Fields(val)[1]
			}
		}

		defer f.Close()
		check(err)
		println(value, "  ", pname, "    ", rval, "\n")
	}

}
