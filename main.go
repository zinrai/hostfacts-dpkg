package main

import (
	"flag"
	"fmt"
	"os"
)

const usage = "usage: hostfacts-dpkg | hostfacts-dpkg -version"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if flag.NArg() > 0 {
		return fmt.Errorf("unexpected arguments %q; %s", flag.Args(), usage)
	}
	if *showVersion {
		printVersion()
		return nil
	}

	out, err := queryDpkg()
	if err != nil {
		return err
	}
	r, err := collect(version, "/", out)
	if err != nil {
		return err
	}
	return printRecord(os.Stdout, r)
}
