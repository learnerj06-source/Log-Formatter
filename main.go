package main

import (
	"fmt"
	"strings"
)

func main() {
	// This is the raw log line we want to format
	line := "2026-01-01 ERROR:disk full"

	// Step 1: Split the line into 2 pieces at the first space
	// before = "2026-01-01" (the date)
	// after  = "ERROR:disk full" (everything else)
	before, after, _ := strings.Cut(line, " ")

	// Step 2: Split "after" into 2 pieces at the colon
	// level   = "ERROR" (the log level)
	// message = "disk full" (the actual message)
	level, message, _ := strings.Cut(after, ":")

	// Step 3: Capitalize the first letter of the message
	// message[0:1] grabs just the first character → "d"
	// strings.ToUpper() converts it to uppercase → "D"
	// message[1:] grabs everything after the first character → "isk full"
	// + glues them together → "Disk full"
	capitalizedMessage := strings.ToUpper(message[0:1]) + message[1:]

	// Step 4: Build the final formatted output string
	// Wrapping the date in brackets, adding space, level, colon+space, and message
	result := "[" + before + "]" + " " + level + ": " + capitalizedMessage

	// Print the final result to the terminal
	fmt.Println(result)
}
