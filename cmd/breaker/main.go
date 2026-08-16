package main

import (
	"fmt"
	"os"
	"time"

	"github.com/Bz-Lxt/breaker"
)

func main() {
	b, err := breaker.New(2, time.Second)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	b.Record(false)
	b.Record(false)
	fmt.Println(b.State(), b.Allow())
}
