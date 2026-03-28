package main

import "fmt"

// Display particle
func GetRedBold(v string, x int, y int) string {
	return fmt.Sprintf("\x1b[%d;%dH\x1b[1;31m%s\x1b[0m", x, y, v)
}
