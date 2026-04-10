package elasticsearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
)

// IndexDocument indexes or updates a document in the given ES index.
// The document is identified by docID; if it already exists it is replaced (upsert).
func (c *Client) IndexDocument(ctx context.Context, index, docID string, body any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("index document marshal: %w", err)
	}

	res, err := c.es.Index(
		index,
		bytes.NewReader(payload),
		c.es.Index.WithContext(ctx),
		c.es.Index.WithDocumentID(docID),
	)
	if err != nil {
		return fmt.Errorf("%w: index %s/%s: %v", ErrIndexUnavailable, index, docID, err)
	}
	defer res.Body.Close()

	if res.IsError() {
		raw, _ := io.ReadAll(res.Body)
		return fmt.Errorf("%w: index %s/%s: %s: %s", ErrIndexUnavailable, index, docID, res.Status(), string(raw))
	}
	return nil
}

// DeleteDocument removes a document from the given ES index.
// Returns nil if the document does not exist (404 is treated as success).
func (c *Client) DeleteDocument(ctx context.Context, index, docID string) error {
	res, err := c.es.Delete(
		index,
		docID,
		c.es.Delete.WithContext(ctx),
	)
	if err != nil {
		return fmt.Errorf("%w: delete %s/%s: %v", ErrIndexUnavailable, index, docID, err)
	}
	defer res.Body.Close()

	// 404 means the document was already absent — not an error for our use-case.
	if res.StatusCode == 404 {
		return nil
	}
	if res.IsError() {
		raw, _ := io.ReadAll(res.Body)
		return fmt.Errorf("%w: delete %s/%s: %s: %s", ErrIndexUnavailable, index, docID, res.Status(), string(raw))
	}
	return nil
}
