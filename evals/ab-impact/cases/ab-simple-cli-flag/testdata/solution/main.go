// Command tally sums the numbers in one or more files, one number per line.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "tally:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	set := flag.NewFlagSet("tally", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	quiet := set.Bool("quiet", false, "print only the number")
	set.BoolVar(quiet, "q", false, "short form of -quiet")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() == 0 {
		return fmt.Errorf("usage: tally FILE...")
	}
	total := 0
	for _, path := range set.Args() {
		sum, err := sumFile(path)
		if err != nil {
			return err
		}
		total += sum
	}
	if *quiet {
		fmt.Fprintln(out, total)
		return nil
	}
	fmt.Fprintf(out, "Total: %d\n", total)
	return nil
}

func sumFile(path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	total := 0
	scanner := bufio.NewScanner(file)
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		n, err := strconv.Atoi(text)
		if err != nil {
			return 0, fmt.Errorf("%s:%d: %q is not a whole number", path, line, text)
		}
		total += n
	}
	return total, scanner.Err()
}
