package main

import (
	"encoding/json"
	"os"
)

// Writing a .json file in Go.
// Build a map (like a python dict), marshal it into bytes,
// and write the bytes to a file.

func main() {
	Name := "Saatvik"
	Age := 16
	Height := 1.6
	data := map[string]any{
		"Name":   Name,
		"Age":    Age,
		"Height": Height,
	}

	// MarshalIndent = same as json.dump in python, but pretty-printed.
	// 0644 is the file permission (read/write for you, read for others).
	out, _ := json.MarshalIndent(data, "", "  ")
	os.WriteFile("exampleDB.json", out, 0644)
}
