package chunker

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

type Chunk struct {
	Heading string `json:"heading"`
	Content string `json:"content"`
}

func ChunkMarkdown(source []byte) []Chunk {
	md := goldmark.New()
	reader := text.NewReader(source)
	doc := md.Parser().Parse(reader)

	var chunks []Chunk
	var currentHeading string
	var currentContent bytes.Buffer

	// Default heading if content appears before any heading
	currentHeading = "Document Start"

	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		switch node := n.(type) {
		case *ast.Heading:
			// Save the previous chunk if it has content
			contentStr := strings.TrimSpace(currentContent.String())
			if contentStr != "" {
				chunks = append(chunks, Chunk{
					Heading: currentHeading,
					Content: contentStr,
				})
				currentContent.Reset()
			}
			
			// Extract new heading text
			currentHeading = string(node.Text(source))

		case *ast.Paragraph:
			currentContent.Write(node.Text(source))
			currentContent.WriteString("\n\n")
		
		case *ast.FencedCodeBlock:
			currentContent.WriteString("```\n")
			for i := 0; i < node.Lines().Len(); i++ {
				line := node.Lines().At(i)
				currentContent.Write(line.Value(source))
			}
			currentContent.WriteString("```\n\n")

		case *ast.ListItem:
			currentContent.WriteString("- ")
			// The content of the list item will be handled by its children (usually a Paragraph)
			// But we need to avoid double newlines, so this is a simplified approach for MVP
		
		case *ast.Text:
			// Fallback text extraction if not captured by Paragraph
			// We skip standard text traversal because Paragraph/Heading block level handling is cleaner
			// unless we do a deep recursive text extraction. For MVP, node.Text(source) on block elements works.
		}

		return ast.WalkContinue, nil
	})

	// Flush the last chunk
	contentStr := strings.TrimSpace(currentContent.String())
	if contentStr != "" {
		chunks = append(chunks, Chunk{
			Heading: currentHeading,
			Content: contentStr,
		})
	}

	return chunks
}
