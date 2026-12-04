package main

import (
	"clearc64/compiler"
	"fmt"
	"io/ioutil"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("clearc64 v%s (CASM v5, x86-64)\n", compiler.CompilerVersion)
		fmt.Println("Usage: clearc64 <input.casm>")
		os.Exit(1)
	}
	data, err := ioutil.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	asm, err := compiler.Compile(string(data))
	if err != nil {
		fmt.Fprintf(os.Stderr, "clearc64: compile error: %v\n", err)
		os.Exit(1)
	}
	outName := os.Args[1][:len(os.Args[1])-len(".casm")] + ".asm"
	if err := ioutil.WriteFile(outName, []byte(asm), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", outName, err)
		os.Exit(1)
	}
	fmt.Printf("clearc64: compiled %s -> %s\n", os.Args[1], outName)
}
