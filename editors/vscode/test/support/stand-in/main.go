// The stand-in does what its standard input says, whatever its options are:
// Node cannot stand in for pcm-fmt, because it refuses --indent.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	var act struct {
		Stdout, Stderr string
		Exit           int
		// Hang is a file to write the process ID to before running on forever.
		Hang string
	}
	if err := json.NewDecoder(os.Stdin).Decode(&act); err != nil {
		panic(err)
	}
	fmt.Fprint(os.Stdout, act.Stdout)
	fmt.Fprint(os.Stderr, act.Stderr)
	if act.Hang != "" {
		if err := os.WriteFile(act.Hang, []byte(strconv.Itoa(os.Getpid())), 0o644); err != nil {
			panic(err)
		}
		time.Sleep(time.Hour)
	}
	os.Exit(act.Exit)
}
