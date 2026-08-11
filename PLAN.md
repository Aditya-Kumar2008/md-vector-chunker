# Project: md-vector-chunker

## Problem
Feeding a GitHub repository's Markdown documentation into an LLM Vector Database (like Pinecone or Qdrant) for RAG (Retrieval-Augmented Generation) yields terrible results if not chunked properly. Splitting blindly by character count cuts code blocks in half and destroys context.

## Solution
A fast Go CLI tool that recursively reads a repository, uses an AST (Abstract Syntax Tree) parser to intelligently chunk Markdown specifically by headers, ensuring that code blocks and related paragraphs stay intact and contextually linked.

## Target User
AI Engineers, Data Scientists, and Backend Developers building RAG applications.

## Architecture
- **Framework**: Go CLI
- **Parser**: `github.com/yuin/goldmark` (the standard Go markdown parser) to walk the AST.
- **Engine**: Accumulates text nodes until a new Heading node is encountered, then flushes the buffer as a discrete "chunk".
- **Output**: JSON Lines (JSONL) format, which is standard for bulk embedding API ingestion.

## MVP Scope
- Command line interface accepting an input Markdown file.
- Generates chunks grouped by Header level.
- Outputs a formatted JSON structure containing `{"heading": "...", "content": "..."}`.

## Stretch Goals
- Support recursive directory scanning (`-dir ./docs`).
- Support character limit fallbacks (if a single heading section exceeds 2000 tokens).

## Success Criteria
- Accurately chunks a complex markdown file without splitting code blocks.
- Test coverage > 60% for the chunking traversal logic.
- 0 errors in CI pipeline.

## Stack
Go
