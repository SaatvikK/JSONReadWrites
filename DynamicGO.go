package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Reading & writing a .json file whose structure you DON'T know in advance.
// Unmarshal into map[string]any — a Go map is exactly like a Python dict,
// so you never need to declare the fields beforehand.
//
// Rules for what comes back:
//   object -> map[string]any,  array -> []any
//   string -> string,  number -> float64,  bool -> bool,  null -> nil

func main() {
	// ---- READ ----
	data, err := os.ReadFile("exampleDB.json")
	if err != nil {
		fmt.Println("Read error:", err)
		return
	}

	var m map[string]any
	err = json.Unmarshal(data, &m)
	if err != nil {
		fmt.Println("Unmarshal error:", err)
		return
	}

	// values are "any", so you type-assert them back to real types.
	// two-value form (v, ok := ...) is safe when you're not sure of the type:
	name, ok := m["Name"].(string)
	fmt.Println("Name is a string:", ok, "-", name)

	// GOTCHA: all numbers come back as float64, even 16 in the file:
	height := m["Height"].(float64)
	fmt.Printf("Height as float64: %v (integer part: %d)\n", height, int(height))

	// nested objects are just nested maps — assert at each level:
	if cfg, ok := m["Config"].(map[string]any); ok {
		fmt.Println("Config keys:", len(cfg))
	}

	// ---- CHANGE (it's just a map now) ----
	m["NewKey"] = 42
	m["Height"] = 1.7

	// ---- WRITE ----
	out, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		fmt.Println("Marshal error:", err)
		return
	}
	err = os.WriteFile("exampleDB.json", out, 0644)
	if err != nil {
		fmt.Println("Write error:", err)
		return
	}
	fmt.Println("Wrote the file back.")
}
