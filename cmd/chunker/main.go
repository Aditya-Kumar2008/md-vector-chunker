package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/Aditya-Kumar2008/md-vector-chunker/pkg/chunker"
)

func main() {
	fileFlag := flag.String("file", "", "Path to the Markdown file to chunk")
	flag.Parse()

	if *fileFlag == "" {
		fmt.Fprintln(os.Stderr, "Error: -file flag is required")
		os.Exit(1)
	}

	content, err := os.ReadFile(*fileFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	chunks := chunker.ChunkMarkdown(content)

	encoder := json.NewEncoder(os.Stdout)
	for _, chunk := range chunks {
		if err := encoder.Encode(chunk); err != nil {
			fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
			os.Exit(1)
		}
	}
}
