package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

const version = "1.0.0"

func main() {
	// Define command-line flags
	inputFile := flag.String("f", "", "Input file to process (uses stdin if not provided)")
	startPattern := flag.String("s", "", "Start pattern (inclusive, required)")
	endPattern := flag.String("e", "", "End pattern (inclusive, required)")
	outputFile := flag.String("o", "", "Output file (optional, defaults to stdout)")
	caseInsensitive := flag.Bool("i", false, "Case insensitive pattern matching")
	useRegex := flag.Bool("P", false, "Treat patterns as regular expressions")
	showVersion := flag.Bool("v", false, "Show version information")

	flag.Parse()

	if *showVersion {
		fmt.Printf("grut version %s\n", version)
		os.Exit(0)
	}

	// Validate required flags
	if *startPattern == "" || *endPattern == "" {
		fmt.Fprintln(os.Stderr, "Error: -s and -e flags are required")
		flag.Usage()
		os.Exit(1)
	}

	// Determine input source
	var reader io.Reader
	if *inputFile != "" {
		file, err := os.Open(*inputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
			os.Exit(1)
		}
		defer file.Close()
		reader = file
	} else {
		reader = os.Stdin
	}

	// Extract chunk
	chunk, err := extractChunk(reader, *startPattern, *endPattern, *caseInsensitive, *useRegex)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Output result
	if *outputFile != "" {
		err = os.WriteFile(*outputFile, []byte(chunk), 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing output file: %v\n", err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "Chunk extracted to: %s\n", *outputFile)
	} else {
		fmt.Print(chunk)
	}
}

func extractChunk(reader io.Reader, startPattern, endPattern string, caseInsensitive, useRegex bool) (string, error) {
	var startMatcher, endMatcher func(string) bool
	var err error

	if useRegex {
		// Compile regex patterns
		flags := ""
		if caseInsensitive {
			flags = "(?i)"
		}

		startRe, err := regexp.Compile(flags + startPattern)
		if err != nil {
			return "", fmt.Errorf("invalid start regex pattern: %w", err)
		}

		endRe, err := regexp.Compile(flags + endPattern)
		if err != nil {
			return "", fmt.Errorf("invalid end regex pattern: %w", err)
		}

		startMatcher = startRe.MatchString
		endMatcher = endRe.MatchString
	} else {
		// Use substring matching
		startMatcher = func(line string) bool {
			if caseInsensitive {
				return strings.Contains(strings.ToLower(line), strings.ToLower(startPattern))
			}
			return strings.Contains(line, startPattern)
		}

		endMatcher = func(line string) bool {
			if caseInsensitive {
				return strings.Contains(strings.ToLower(line), strings.ToLower(endPattern))
			}
			return strings.Contains(line, endPattern)
		}
	}

	var result strings.Builder
	scanner := bufio.NewScanner(reader)
	inChunk := false
	foundStart := false

	foundEnd := false

	for scanner.Scan() {
		line := scanner.Text()

		// Check for start pattern
		if !inChunk && startMatcher(line) {
			inChunk = true
			foundStart = true
			result.WriteString(line)
			result.WriteString("\n")

			// Check if end pattern is on the same line
			if endMatcher(line) {
				foundEnd = true
				break
			}
			continue
		}

		// If we're inside the chunk, collect lines
		if inChunk {
			result.WriteString(line)
			result.WriteString("\n")

			// Check for end pattern
			if endMatcher(line) {
				foundEnd = true
				break
			}
		}
	}

	if err = scanner.Err(); err != nil {
		return "", fmt.Errorf("error reading input: %w", err)
	}

	if !foundStart {
		return "", fmt.Errorf("start pattern '%s' not found", startPattern)
	}

	if !foundEnd {
		return "", fmt.Errorf("end pattern '%s' not found after start pattern", endPattern)
	}

	return result.String(), nil
}
