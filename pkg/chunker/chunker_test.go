package chunker

import (
	"strings"
	"testing"
)

func TestChunkMarkdown(t *testing.T) {
	mdContent := []byte("This is intro text before a heading.\n\n# First Heading\n\nHere is a paragraph under the first heading.\n\n```go\nfunc main() {\n    println(\"Code block remains intact!\")\n}\n```\n\n## Second Heading\n\nAnother paragraph here.\n")

	chunks := ChunkMarkdown(mdContent)

	if len(chunks) != 3 {
		t.Fatalf("Expected 3 chunks, got %d", len(chunks))
	}

	if chunks[0].Heading != "Document Start" {
		t.Errorf("Expected 'Document Start', got '%s'", chunks[0].Heading)
	}

	if chunks[1].Heading != "First Heading" {
		t.Errorf("Expected 'First Heading', got '%s'", chunks[1].Heading)
	}

	if chunks[2].Heading != "Second Heading" {
		t.Errorf("Expected 'Second Heading', got '%s'", chunks[2].Heading)
	}

	if !strings.Contains(chunks[1].Content, "Code block remains intact!") {
		t.Errorf("Code block content missing from chunk 1")
	}
}
