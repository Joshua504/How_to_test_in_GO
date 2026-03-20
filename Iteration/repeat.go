package main

import "strings"

const count = 5

func Repeat(char string) string {
	var repeat strings.Builder

	for i := 0; i < count; i++ {
		repeat.WriteString(char)
	}

	return repeat.String()
}
