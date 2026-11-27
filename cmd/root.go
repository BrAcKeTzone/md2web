package cmd

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"md2web/internal/builder"
	"md2web/internal/converter"
)

func Execute() error {
	flags := flag.NewFlagSet("md2web", flag.ContinueOnError)

	unselectable := flags.Bool(
		"u",
		false,
		"disable text selection and copying in the generated HTML",
	)

	flags.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: md2web [-u] <file.md>")
		fmt.Fprintln(os.Stderr, "\nOptions:")
		flags.PrintDefaults()
	}

	if err := flags.Parse(os.Args[1:]); err != nil {
		return err
	}

	args := flags.Args()

	if len(args) != 1 {
		flags.Usage()
		return fmt.Errorf("exactly one Markdown input file is required")
	}

	inputPath := args[0]

	// Validate file extension.
	ext := strings.ToLower(filepath.Ext(inputPath))

	if ext != ".md" && ext != ".markdown" {
		return fmt.Errorf(
			"unsupported file extension %q: expected .md or .markdown",
			ext,
		)
	}

	// Resolve absolute input path.
	absoluteInput, err := filepath.Abs(inputPath)
	if err != nil {
		return fmt.Errorf("could not resolve input path: %w", err)
	}

	// Check whether the input exists.
	info, err := os.Stat(absoluteInput)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("input file does not exist: %s", inputPath)
		}

		return fmt.Errorf("could not access input file: %w", err)
	}

	// Ensure input is a regular file.
	if !info.Mode().IsRegular() {
		return fmt.Errorf("input is not a regular file: %s", inputPath)
	}

	// Read Markdown source.
	source, err := os.ReadFile(absoluteInput)
	if err != nil {
		return fmt.Errorf("could not read Markdown file: %w", err)
	}

	// Convert Markdown into HTML.
	htmlContent, err := converter.Convert(source)
	if err != nil {
		return fmt.Errorf("Markdown conversion failed: %w", err)
	}

	// Generate output filename.
	outputPath := strings.TrimSuffix(
		absoluteInput,
		filepath.Ext(absoluteInput),
	) + ".html"

	// Generate standalone HTML document.
	if err := builder.WritePage(
		outputPath,
		htmlContent,
		*unselectable,
	); err != nil {
		return fmt.Errorf("HTML generation failed: %w", err)
	}

	fmt.Println("Markdown successfully converted!")
	fmt.Printf("Input:  %s\n", absoluteInput)
	fmt.Printf("Output: %s\n", outputPath)

	if *unselectable {
		fmt.Println("Text protection: Enabled")
	} else {
		fmt.Println("Text protection: Disabled")
	}

	return nil
}
