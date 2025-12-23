package client

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"tui-client/internal/model"
)

type ServiceClient struct {
	serviceURL string
	httpClient *http.Client
}

func NewServiceClient(serviceURL string, insecureSkipTLS bool) *ServiceClient {
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
	}
	if insecureSkipTLS {
		httpClient.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
	}
	return &ServiceClient{
		serviceURL: strings.TrimSuffix(serviceURL, "/"),
		httpClient: httpClient,
	}
}

func (c *ServiceClient) CallHello(token string) (*model.HelloResponse, error) {
	req, err := http.NewRequest("GET", c.serviceURL+"/v1/hello", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errBody map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&errBody)
		if msg, ok := errBody["message"].(string); ok {
			return nil, fmt.Errorf("API call failed: %s", msg)
		}
		return nil, fmt.Errorf("API call failed: status %d", resp.StatusCode)
	}

	var helloResp model.HelloResponse
	if err := json.NewDecoder(resp.Body).Decode(&helloResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &helloResp, nil
}
