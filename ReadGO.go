package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Reading a .json file in Go.
// The file is read as bytes, then unmarshalled into a map
// (like a python dict). Keys are strings, values are "any".

func main() {
	// 1. Opening + reading the .json file.
	Data, err := os.ReadFile("exampleDB.json")
	if err != nil {
		fmt.Println("error reading file:", err)
		return
	}

	// 2. Unmarshalling = turning the bytes into a Go value.
	//    &ParsedData passes the map BY REFERENCE so json can fill it.
	var ParsedData map[string]any
	err = json.Unmarshal(Data, &ParsedData)
	if err != nil {
		fmt.Println("error parsing json:", err)
		return
	}

	// 3. Use it like any map: range gives (key, value) pairs.
	fmt.Println("The full .json file:\n", ParsedData)
	for _, value := range ParsedData {
		fmt.Println(value) // "key" is the KEY. ParsedData[key] is the value of key "key"
	}
}
