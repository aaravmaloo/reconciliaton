package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reconcile/pkg/reconcile"
	"strings"
)

func main() {
	format := flag.String("format", "auto", "File format (text, csv, json, auto)")
	ignoreCase := flag.Bool("ignore-case", false, "Ignore case during comparison")
	flag.Parse()

	args := flag.Args()
	if len(args) < 2 {
		fmt.Println("Usage: reconcile [options] <file1> <file2>")
		flag.PrintDefaults()
		os.Exit(1)
	}

	file1Path := args[0]
	file2Path := args[1]

	reconciler := reconcile.NewReconciler()
	reconciler.RegisterNormalizer("text", &reconcile.TextNormalizer{})
	reconciler.RegisterNormalizer("csv", &reconcile.CSVNormalizer{})
	reconciler.RegisterNormalizer("json", &reconcile.JSONNormalizer{})

	f1, err := os.Open(file1Path)
	if err != nil {
		fmt.Printf("Error opening file 1: %v\n", err)
		os.Exit(1)
	}
	defer f1.Close()

	f2, err := os.Open(file2Path)
	if err != nil {
		fmt.Printf("Error opening file 2: %v\n", err)
		os.Exit(1)
	}
	defer f2.Close()

	usedFormat := *format
	if usedFormat == "auto" {
		ext := strings.ToLower(filepath.Ext(file1Path))
		switch ext {
		case ".csv":
			usedFormat = "csv"
		case ".json":
			usedFormat = "json"
		default:
			usedFormat = "text"
		}
	}

	norm, ok := reconciler.Normalizers[usedFormat]
	if !ok {
		fmt.Printf("Unsupported format: %s\n", usedFormat)
		os.Exit(1)
	}

	lines1, err := norm.Normalize(f1, *ignoreCase)
	if err != nil {
		fmt.Printf("Error normalizing file 1: %v\n", err)
		os.Exit(1)
	}

	lines2, err := norm.Normalize(f2, *ignoreCase)
	if err != nil {
		fmt.Printf("Error normalizing file 2: %v\n", err)
		os.Exit(1)
	}

	result := reconciler.Compare(lines1, lines2)
	reconciler.PrintDiff(result)
}
