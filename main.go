package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
)

const usage = "usage: hostfacts-dpkg [-output FILE] | hostfacts-dpkg -version"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	output := flag.String("output", "", "write to `FILE`, replaced whole, instead of stdout")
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
	var buf bytes.Buffer
	if err := printRecord(&buf, r); err != nil {
		return err
	}
	return writeOutput(*output, buf.Bytes())
}
