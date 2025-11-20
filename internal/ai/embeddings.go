package ai

import (
	"context"
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"

	openai "github.com/sashabaranov/go-openai"
)

// ---------------------------
//  MOCK EMBEDDINGS
// ---------------------------

func GenerateMockEmbedding(text string) []float32 {
	const dim = 1536

	hash := sha1.Sum([]byte(text))
	seed := int64(binary.BigEndian.Uint64(hash[:8]))
	r := rand.New(rand.NewSource(seed))

	embedding := make([]float32, dim)
	for i := 0; i < dim; i++ {
		embedding[i] = r.Float32()
	}

	return embedding
}

// ---------------------------
//  REAL OPENAI EMBEDDINGS
// ---------------------------

func GenerateEmbedding(text string) ([]float32, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("missing OPENAI_API_KEY")
	}

	client := openai.NewClient(apiKey)
	ctx := context.Background()

	resp, err := client.CreateEmbeddings(ctx, openai.EmbeddingRequest{
		Model: openai.SmallEmbedding3,
		Input: []string{text},
	})

	if err != nil {
		return nil, err
	}

	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("no embeddings returned")
	}

	return resp.Data[0].Embedding, nil
}

// ---------------------------
//  TOGGLE & SELECTOR
// ---------------------------

func SelectEmbedding(text string) ([]float32, error) {
	useMock := os.Getenv("USE_MOCK_EMBEDDINGS") == "true"

	if useMock {
		return GenerateMockEmbedding(text), nil
	}

	return GenerateEmbedding(text)
}
