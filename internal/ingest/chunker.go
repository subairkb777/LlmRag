package ingest

import "log"

func ChunkText(text string, size int) []string {
	log.Printf("   [Chunker] Input text length: %d, chunk size: %d", len(text), size)
	var chunks []string
	runes := []rune(text)

	for i := 0; i < len(runes); i += size {
		end := i + size
		if end > len(runes) {
			end = len(runes)
		}
		chunk := string(runes[i:end])
		log.Printf("   [Chunker] Created chunk %d: start=%d, end=%d, length=%d", len(chunks)+1, i, end, len(chunk))
		chunks = append(chunks, chunk)
	}
	log.Printf("   [Chunker] Total chunks created: %d", len(chunks))
	return chunks
}
