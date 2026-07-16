package main

import(
	"strings"
)

func cleanInput(text string) []string {
	words := strings.Fields(strings.ToLower(strings.Trim(text, " ")))
	return words
}