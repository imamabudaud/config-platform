package configclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

type Client struct {
	serverURL  string
	appName    string
	token      string
	metadata   map[string]string
	httpClient *http.Client
}

type ConfigResponse struct {
	ID      uint   `json:"id"`
	Version int    `json:"version"`
	Data    string `json:"data"`
	Schema  string `json:"schema"`
}

type HeartbeatRequest struct {
	Version string `json:"version"`
}

// NewClient creates a new configuration client
func NewClient(serverURL, appName, token string, metadata map[string]string) *Client {
	return &Client{
		serverURL: serverURL,
		appName:   appName,
		token:     token,
		metadata:  metadata,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// SetMetadata sets a metadata key-value pair
func (c *Client) SetMetadata(key, value string) {
	if c.metadata == nil {
		c.metadata = make(map[string]string)
	}
	c.metadata[key] = value
}

// formatMetadata converts metadata to semicolon-separated format
func (c *Client) formatMetadata() string {
	if len(c.metadata) == 0 {
		return ""
	}

	var pairs []string
	for key, value := range c.metadata {
		// Convert to lowercase and format as key=value
		pairs = append(pairs, fmt.Sprintf("%s=%s", strings.ToLower(key), strings.ToLower(value)))
	}

	// Sort the pairs for consistent ordering
	sort.Strings(pairs)

	return strings.Join(pairs, ";")
}

// GetConfig retrieves the configuration for the client's app
func (c *Client) GetConfig() (*ConfigResponse, error) {
	// Backend will get the proper config for given token (env is embedded in the token)
	url := fmt.Sprintf("%s/api/v1/client/%s/config", c.serverURL, c.appName)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.token)

	if len(c.metadata) > 0 {
		req.Header.Set("X-Client-Metadata", c.formatMetadata())
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get config: %s", resp.Status)
	}

	var config ConfigResponse
	if err := json.NewDecoder(resp.Body).Decode(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// SendHeartbeat sends a heartbeat to the server
func (c *Client) SendHeartbeat(version string) error {
	url := fmt.Sprintf("%s/api/v1/client/%s/heartbeat", c.serverURL, c.appName)

	heartbeat := HeartbeatRequest{
		Version: version,
	}

	body, _ := json.Marshal(heartbeat)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	if len(c.metadata) > 0 {
		req.Header.Set("X-Client-Metadata", c.formatMetadata())
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to send heartbeat: %s", resp.Status)
	}

	return nil
}

// StartHeartbeat starts a periodic heartbeat with the specified interval
func (c *Client) StartHeartbeat(version string, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			if err := c.SendHeartbeat(version); err != nil {
				fmt.Printf("Failed to send heartbeat: %v\n", err)
			}
		}
	}()
}
