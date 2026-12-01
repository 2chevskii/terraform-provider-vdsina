package client

import (
	"context"
	"encoding/json"
	"fmt"
)

// ServiceRequest checks the VDSina envelope before decoding its data payload.
func (c *Client) ServiceRequest(ctx context.Context, method, path string, query map[string]string, body, result interface{}) error {
	var envelope struct {
		Status  string          `json:"status"`
		Message string          `json:"status_msg"`
		Data    json.RawMessage `json:"data"`
	}
	if err := c.NewRequest(method, path, body).SetQueryParams(query).Do(ctx, &envelope); err != nil {
		return err
	}
	if envelope.Status != "ok" {
		return fmt.Errorf("%s %s: %s (%s)", method, path, envelope.Message, envelope.Status)
	}
	if result != nil && len(envelope.Data) > 0 {
		return json.Unmarshal(envelope.Data, result)
	}
	return nil
}
