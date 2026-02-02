// Command g2pk converts Korean text to its phonetic representation.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/kang0j/g2pk-go"
)

func main() {
	var (
		descriptive = flag.Bool("d", false, "Use descriptive (colloquial) pronunciation")
		verbose     = flag.Bool("v", false, "Show detailed conversion process")
		groupVowels = flag.Bool("g", false, "Normalize vowels that speakers don't distinguish")
		noSyl       = flag.Bool("j", false, "Output jamo instead of syllables")
		mecabDir    = flag.String("mecab", "", "MeCab dictionary directory path")
		cmuPath     = flag.String("cmu", "", "CMU dictionary file path")
		interactive = flag.Bool("i", false, "Interactive mode (read from stdin)")
	)

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] [text...]\n\n", os.Args[0])
		fmt.Fprintln(os.Stderr, "Convert Korean text to phonetic representation.")
		fmt.Fprintln(os.Stderr, "\nOptions:")
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "\nExamples:")
		fmt.Fprintln(os.Stderr, "  g2pk '학교에 갔다'")
		fmt.Fprintln(os.Stderr, "  g2pk -d '나의 친구'")
		fmt.Fprintln(os.Stderr, "  g2pk -i  # interactive mode")
		fmt.Fprintln(os.Stderr, "  echo '안녕하세요' | g2pk -i")
	}

	flag.Parse()

	// Initialize G2p
	var g2p *g2pk.G2p
	var err error

	if *mecabDir != "" || *cmuPath != "" {
		var mecab g2pk.MeCabInterface
		if *mecabDir != "" {
			mecab, err = g2pk.NewMeCab(*mecabDir)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: Failed to initialize MeCab: %v\n", err)
				mecab = nil
			}
		}
		g2p, err = g2pk.New(mecab, *cmuPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error initializing G2p: %v\n", err)
			os.Exit(1)
		}
	} else {
		g2p = g2pk.NewSimple()
	}

	opts := g2pk.Options{
		Descriptive: *descriptive,
		Verbose:     *verbose,
		GroupVowels: *groupVowels,
		ToSyl:       !*noSyl,
	}

	if *interactive || flag.NArg() == 0 {
		// Interactive mode or pipe input
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			text := scanner.Text()
			if text == "" {
				continue
			}
			result := g2p.Convert(text, opts)
			fmt.Println(result)
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Process command line arguments
		text := strings.Join(flag.Args(), " ")
		result := g2p.Convert(text, opts)
		fmt.Println(result)
	}
}
