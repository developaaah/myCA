package main

import (
	"fmt"
	"log"
	"os"

	"gitlab.com/developaaah/myca/internal/core"
	"gitlab.com/developaaah/myca/internal/usage"
)

func main() {
	log.SetFlags(0)

	if len(os.Args) < 2 {
		usage.Header()
		usage.Usage()
		os.Exit(0)
	}

	cmd := os.Args[1]

	switch cmd {
	case "ca":
		core.RunCA(os.Args[2:])
	case "cert":
		core.RunCert(os.Args[2:])
	case "help", "-h", "--help":
		usage.Header()
		usage.Usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %q\n", cmd)
		usage.Usage()
		os.Exit(1)
	}
}
