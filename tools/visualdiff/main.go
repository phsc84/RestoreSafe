// Command visualdiff compares the GUI shots of two builds, A (base) and B
// (changed), taken in one run on one machine, and writes an HTML report of
// what changed (docs/SPEC-gui-automation.md section 4):
//
//	go run ./tools/visualdiff -a <dir> -b <dir> -out <dir> [-noise <dir>] [-masks <file>] [-tolerance <file>] [-fact key=value]...
//
// Exit code 0 when every shot is identical, 1 when any changed, was added,
// removed or is unstable, 2 on an error.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/phsc84/restoresafe/tools/visualdiff/compare"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// facts collects the -fact flags in order.
type facts []compare.Fact

func (f *facts) String() string { return fmt.Sprint(*f) }

func (f *facts) Set(v string) error {
	k, val, ok := strings.Cut(v, "=")
	if !ok {
		return fmt.Errorf("want key=value, got %q", v)
	}
	*f = append(*f, compare.Fact{Key: k, Value: val})
	return nil
}

func run(args []string) int {
	fs := flag.NewFlagSet("visualdiff", flag.ContinueOnError)
	a := fs.String("a", "", "directory with the shots of build A")
	b := fs.String("b", "", "directory with the shots of build B")
	out := fs.String("out", "", "directory for report.html and its images")
	masksFile := fs.String("masks", "", "file of masked rectangles, in DIP")
	toleranceFile := fs.String("tolerance", "", "file of tolerated pixel counts")
	noise := fs.String("noise", "", "directory with the shots of a second run of build A: what differs from A is masked")
	var fx facts
	fs.Var(&fx, "fact", "a key=value line for the report's header (repeatable)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *a == "" || *b == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "visualdiff: -a, -b and -out are required")
		fs.Usage()
		return 2
	}
	opts, err := readOptions(*masksFile, *toleranceFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "visualdiff:", err)
		return 2
	}
	opts.Noise = *noise
	results, err := compare.Compare(*a, *b, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "visualdiff:", err)
		return 2
	}
	if err := os.MkdirAll(*out, 0o750); err != nil {
		fmt.Fprintln(os.Stderr, "visualdiff:", err)
		return 2
	}
	if err := compare.WriteReport(*out, *a, *b, results, fx); err != nil {
		fmt.Fprintln(os.Stderr, "visualdiff:", err)
		return 2
	}
	c := compare.Counts(results)
	fmt.Printf("%d shots: %d identical, %d changed, %d added, %d removed, %d unstable\n",
		len(results), c[compare.Identical], c[compare.Changed], c[compare.Added], c[compare.Removed], c[compare.Unstable])
	for _, g := range compare.Groups(results) {
		fmt.Printf("  %-9s %s (%d)\n", g.Class, g.Screen, len(g.Shots))
	}
	fmt.Println("Report:", *out+string(os.PathSeparator)+"report.html")
	return compare.ExitCode(results)
}

// readOptions reads the masks and tolerance files; an empty name reads
// nothing.
func readOptions(masks, tolerance string) (compare.Options, error) {
	var opts compare.Options
	for _, f := range []struct {
		name  string
		masks bool
		into  *[]compare.Rule
	}{{masks, true, &opts.Masks}, {tolerance, false, &opts.Tolerances}} {
		if f.name == "" {
			continue
		}
		data, err := os.ReadFile(f.name)
		if err != nil {
			return opts, err
		}
		rules, err := compare.ParseRules(string(data), f.masks)
		if err != nil {
			return opts, fmt.Errorf("%s: %w", f.name, err)
		}
		*f.into = rules
	}
	return opts, nil
}
