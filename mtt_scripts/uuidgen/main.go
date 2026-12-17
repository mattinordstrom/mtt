package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/oklog/ulid/v2"
	"golang.design/x/clipboard"
)

const LightBlue = "\x1b[96m"
const Reset = "\x1b[0m"

func main() {
	ulidFlag := flag.Bool("ulid", false, "Print ULID instead of UUID")
	flag.Parse()

	var id string

	if *ulidFlag {
		id = ulid.Make().String()
	} else {
		id = uuid.New().String()
	}

	if err := clipboard.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: failed to initialize clipboard: %v\n", err)
		os.Exit(1)
	}
	if _, err := clipboard.Write(context.Background(), clipboard.FmtText, []byte(id)); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: failed to write clipboard: %v\n", err)
		os.Exit(1)
	}

	// Need a short sleep here to ensure clipboard is updated (TODO use wl-copy instead on Wayland?)
	time.Sleep(300 * time.Millisecond)

	//got := clipboard.Read(clipboard.FmtText)
	//fmt.Fprintf(os.Stderr, "DEBUG: clipboard now has: %s\n", string(got))

	fmt.Println(string(LightBlue) + id + string(Reset))
}
