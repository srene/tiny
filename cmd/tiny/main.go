package main

import (
	"fmt"
	"io"
	"os"

	"github.com/srene/tiny/store"
)

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	s := store.New()
	if err := s.Apply(data); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, key := range os.Args[1:] {
		fmt.Printf("%s=%x\n", key, s.Get(key))
	}
}
