# md-vector-chunker

## Problem
Feeding a GitHub repository's Markdown documentation into an LLM Vector Database (like Pinecone or Qdrant) for RAG (Retrieval-Augmented Generation) yields terrible results if not chunked properly. Splitting blindly by character count cuts code blocks in half and destroys semantic context.

## Solution
A fast Go CLI tool that uses an AST (Abstract Syntax Tree) parser to intelligently chunk Markdown specifically by headers, ensuring that code blocks and related paragraphs stay intact and contextually linked.

## Target User
AI Engineers, Data Scientists, and Backend Developers building RAG applications.

## Setup Instructions

### Prerequisites
- Go 1.22+

### Installation
```bash
git clone https://github.com/Aditya-Kumar2008/md-vector-chunker.git
cd md-vector-chunker
go build -o chunker ./cmd/chunker
```

### Usage
Run the CLI, providing the path to a Markdown file:
```bash
./chunker -file ./my-docs.md
```

**Example Output (JSON Lines format for direct DB ingestion):**
```json
{"heading":"Document Start","content":"This is the introduction."}
{"heading":"Architecture","content":"The system uses a fast queue.\n\n```go\nfunc main() {\n    // Code stays intact!\n}\n```"}
{"heading":"Setup","content":"Run npm install."}
```

## Architecture
- **Framework**: Go CLI (`flag` package).
- **Parser Engine**: Uses `github.com/yuin/goldmark` to walk the AST of the Markdown file.
- **Chunking Logic**: Accumulates text nodes, lists, and code blocks continuously until a new `Heading` node is encountered, at which point the buffer is flushed and emitted as a discrete JSON chunk.
