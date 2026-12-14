package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	n := int64(100000000)
	if len(os.Args) > 1 {
		if v, err := strconv.ParseInt(os.Args[1], 10, 64); err == nil {
			n = v
		}
	}
	var sum int64
	for i := int64(0); i < n; i++ {
		sum += i
	}
	fmt.Println(sum)
}
