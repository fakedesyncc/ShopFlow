package elastic

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
)

// es client wrapper, xd
type Client struct {
	*elasticsearch.Client
}

func New(addr string) (*Client, error) {
	cfg := elasticsearch.Config{Addresses: []string{addr}}
	es, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	return &Client{Client: es}, nil
}

func (c *Client) Search(ctx context.Context, index string, body map[string]interface{}) (*esapi.Response, error) {
	bs, _ := json.Marshal(body)
	req := esapi.SearchRequest{Index: []string{index}, Body: bytes.NewReader(bs)}
	return req.Do(ctx, c.Client)
}
