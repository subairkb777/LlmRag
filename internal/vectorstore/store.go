package vectorstore

import "log"

type Document struct {
	ID        string
	Text      string
	Embedding []float32
}

type scored struct {
	doc   Document
	score float64
}

type InMemoryStore struct {
	docs []Document
}

func NewInMemoryStore() *InMemoryStore {
	log.Println("   [VectorStore] Initializing in-memory store")
	return &InMemoryStore{}
}

func (s *InMemoryStore) Add(id, text string, embedding []float32) {
	log.Printf("   [VectorStore] Adding document: %s (text length: %d, embedding dim: %d)", id, len(text), len(embedding))
	s.docs = append(s.docs, Document{
		ID:        id,
		Text:      text,
		Embedding: embedding,
	})
	log.Printf("   [VectorStore] Total documents in store: %d", len(s.docs))
}

func (s *InMemoryStore) Search(query []float32, topK int) []Document {
	log.Printf("   [VectorStore] Searching %d documents for top %d matches", len(s.docs), topK)
	var scores []scored
	for _, d := range s.docs {
		score := CosineSimilarity(query, d.Embedding)
		log.Printf("   [VectorStore] Similarity for %s: %.4f", d.ID, score)
		scores = append(scores, scored{d, score})
	}

	sortByScore(scores)
	log.Println("   [VectorStore] Documents sorted by similarity score")

	var result []Document
	for i := 0; i < topK && i < len(scores); i++ {
		log.Printf("   [VectorStore] Rank %d: %s (score: %.4f)", i+1, scores[i].doc.ID, scores[i].score)
		result = append(result, scores[i].doc)
	}

	log.Printf("   [VectorStore] Returning %d documents", len(result))
	return result
}
