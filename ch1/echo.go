package main

import (
	"fmt"
	"os"
	"strings"
)

func echo1() {
	args := os.Args[1:]
	sep := " "

	var op string
	for i := 0; i < len(args); i++ {
		op += args[i] + sep
	}

	fmt.Println(op)
}

func echo2() {
	args := os.Args[1:]
	var op string
	var sep string
	for _, arg := range args {
		op += sep + arg
		sep = ","
	}

	fmt.Println(op)
}

func echo3() {
	args := strings.Join(os.Args[1:], "|")
	fmt.Println(args)
}
