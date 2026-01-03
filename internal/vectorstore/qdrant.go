package vectorstore

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type Point struct {
	ID      string            `json:"id"`
	Vector  []float32         `json:"vector"`
	Payload map[string]string `json:"payload"`
}

func InsertPoint(collection string, point Point) error {
	body := map[string]interface{}{
		"points": []Point{point},
	}

	b, _ := json.Marshal(body)

	resp, err := http.Post(
		fmt.Sprintf("http://localhost:6333/collections/%s/points", collection),
		"application/json",
		bytes.NewBuffer(b),
	)

	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}
