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

type procses struct {
	pid  int
	name string
	ram  int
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
	proc := []procses{}
	for _, value := range procs {
		path := filepath.Join("/proc", value, "status")
		f, err := os.Open(path)
		check(err)
		scanner := bufio.NewScanner(f)
		var pname string
		var rval int
		for scanner.Scan() {
			if val := scanner.Text(); strings.Contains(val, "Name") {
				pname = strings.Fields(val)[1]
			} else if val := scanner.Text(); strings.Contains(val, "VmRSS") {
				rval, err = strconv.Atoi(strings.Fields(val)[1])
				check(err)
			}
		}
		defer f.Close()
		pid, err := strconv.Atoi(value)
		check(err)
		proc = append(proc, procses{pid: pid, name: pname, ram: rval})
	}

}
