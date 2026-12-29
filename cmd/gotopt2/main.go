// Package main is the program gotopt2, for parsing command line arguments.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/filmil/gotopt2/pkg/opts"
)

// run handles validation separately so required flags and environment values are
// only checked when parsing the user's arguments, not when checking a config.
func run(r io.Reader, args []string, w io.Writer) error {
	if len(args) == 0 || args[0] != "validate" {
		return opts.Run(r, args, w)
	}
	if len(args) != 1 {
		return fmt.Errorf("usage: gotopt2 validate < config.yaml")
	}
	c, err := opts.ParseConfig(r)
	if err != nil {
		return err
	}
	seen := make(map[string]bool)
	for _, f := range c.Flags {
		// Check names before GenerateFlagSet, since flag registration panics
		// on duplicate names and names starting with '-' or containing '='.
		if f.Name == "" || strings.HasPrefix(f.Name, "-") || strings.Contains(f.Name, "=") {
			return fmt.Errorf("invalid flag name %q", f.Name)
		}
		if seen[f.Name] {
			return fmt.Errorf("duplicate flag name %q", f.Name)
		}
		seen[f.Name] = true
		if f.Type < opts.FTString || f.Type > opts.FTStringList {
			return fmt.Errorf("unknown type for flag %q", f.Name)
		}
	}
	// Registering the flags validates typed defaults without parsing arguments.
	_, err = opts.GenerateFlagSet(c)
	return err
}

func main() {
	go func() {
		// This goroutine will not run if the program exits before the
		// pause expires.
		const pause = 10
		<-time.After(pause * time.Second)
		fmt.Fprintf(os.Stderr, "gotopt2: %v seconds passed, did you forget to pass config as stdin?\n", pause)
		os.Exit(12)
	}()
	if err := run(os.Stdin, os.Args[1:], os.Stdout); err != nil {
		if len(os.Args) > 1 && os.Args[1] == "validate" {
			fmt.Fprintf(os.Stderr, "gotopt2 validate: %v\n", err)
		}
		if err == flag.ErrHelp {
			// flag.ErrHelp means that the flag parser has written out the
			// usage. We exit with code 11 to signal help (fixes issue #11).
			os.Exit(11)
		}
		os.Exit(142)
	}
}
