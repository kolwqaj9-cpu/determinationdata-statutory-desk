package main

import (
	"fmt"
	"os"

	"github.com/kolwqaj9-cpu/determinationdata-statutory-desk"
)

func main() {
	src := ""
	if len(os.Args) > 1 {
		src = os.Args[1]
	}
	fmt.Println(statutorydesk.GateURL(src))
}
