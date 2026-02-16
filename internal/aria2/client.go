package aria2

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Client represents an aria2 RPC client
type Client struct {
	endpoint string
	http     *http.Client
}

// NewClient creates a new aria2 RPC client
func NewClient(endpoint string) *Client {
	return &Client{
		endpoint: endpoint,
		http:     &http.Client{},
	}
}

// RPCRequest represents a JSON-RPC request
type RPCRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      string        `json:"id"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
}

// RPCResponse represents a JSON-RPC response
type RPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      string          `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// RPCError represents a JSON-RPC error
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// AddUri adds a new download
func (c *Client) AddUri(uri string, options map[string]interface{}) (string, error) {
	params := []interface{}{
		[]string{uri},
	}

	if options != nil {
		params = append(params, options)
	}

	var result string
	err := c.call("aria2.addUri", params, &result)
	return result, err
}

// GetStatus retrieves download status
func (c *Client) GetStatus(gid string) (*DownloadStatus, error) {
	var status DownloadStatus
	err := c.call("aria2.getStatus", []interface{}{gid}, &status)
	return &status, err
}

// Pause pauses a download
func (c *Client) Pause(gid string) (string, error) {
	var result string
	err := c.call("aria2.pause", []interface{}{gid}, &result)
	return result, err
}

// Unpause resumes a paused download
func (c *Client) Unpause(gid string) (string, error) {
	var result string
	err := c.call("aria2.unpause", []interface{}{gid}, &result)
	return result, err
}

// Remove removes a download
func (c *Client) Remove(gid string) (string, error) {
	var result string
	err := c.call("aria2.remove", []interface{}{gid}, &result)
	return result, err
}

// GetGlobalStat retrieves global statistics
func (c *Client) GetGlobalStat() (*GlobalStat, error) {
	var stat GlobalStat
	err := c.call("aria2.getGlobalStat", []interface{}{}, &stat)
	return &stat, err
}

// TellActive tells active downloads
func (c *Client) TellActive() ([]DownloadStatus, error) {
	var statuses []DownloadStatus
	err := c.call("aria2.tellActive", []interface{}{}, &statuses)
	return statuses, err
}

// TellStopped tells stopped downloads
func (c *Client) TellStopped(offset, num int) ([]DownloadStatus, error) {
	var statuses []DownloadStatus
	err := c.call("aria2.tellStopped", []interface{}{offset, num}, &statuses)
	return statuses, err
}

// GetVersion returns aria2 version
func (c *Client) GetVersion() (*Version, error) {
	var version Version
	err := c.call("aria2.getVersion", []interface{}{}, &version)
	return &version, err
}

// call makes a JSON-RPC call
func (c *Client) call(method string, params []interface{}, result interface{}) error {
	req := RPCRequest{
		JSONRPC: "2.0",
		ID:      "1",
		Method:  method,
		Params:  params,
	}

	reqBody, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.http.Post(c.endpoint, "application/json", bytes.NewReader(reqBody))
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	var rpcResp RPCResponse
	if err := json.Unmarshal(body, &rpcResp); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if rpcResp.Error != nil {
		return fmt.Errorf("RPC error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}

	if result != nil {
		if err := json.Unmarshal(rpcResp.Result, result); err != nil {
			return fmt.Errorf("failed to unmarshal result: %w", err)
		}
	}

	return nil
}
