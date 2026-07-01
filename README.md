# Log Formatter

## What this program does
Formats raw server log entries into a clean, readable structure.

## Input
2026-01-01 ERROR:disk full
2026-01-02 INFO:user logged in

## Output
[2026-01-01] ERROR: Disk full
[2026-01-02] INFO: User logged in

## What I learned
- Using `strings.Cut` to split a string into exactly 2 pieces
- String slicing (`string[0:1]`, `string[1:]`) to grab characters by position
- `strings.ToUpper` to capitalize the first letter of a word
- String concatenation with `+` to build the final output

## How to run

go run main.go