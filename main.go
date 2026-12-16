package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	total, err := Sum(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(total)
}

// Sum parses decimal integers and returns their total.
func Sum(args []string) (int, error) {
	total := 0
	for _, arg := range args {
		n, err := strconv.Atoi(arg)
		if err != nil {
			return 0, fmt.Errorf("不是整数: %s", arg)
		}
		total += n
	}
	return total, nil
}
