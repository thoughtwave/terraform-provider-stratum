package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// StratumClient is a minimal HTTP client for the Stratum REST API.
type StratumClient struct {
	APIURL string
	APIKey string
	http   *http.Client
}

func NewClient(apiURL, apiKey string) *StratumClient {
	return &StratumClient{
		APIURL: apiURL,
		APIKey: apiKey,
		http:   &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *StratumClient) do(method, path string, body interface{}, out interface{}) error {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, c.APIURL+path, bodyReader)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("request %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		var apiErr struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}
		_ = json.Unmarshal(respBody, &apiErr)
		msg := apiErr.Error
		if msg == "" {
			msg = apiErr.Message
		}
		if msg == "" {
			msg = string(respBody)
		}
		return fmt.Errorf("stratum API %s %s: %d %s", method, path, resp.StatusCode, msg)
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

// --- Types ---

type ProviderCredential struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type Instance struct {
	ID                 string                 `json:"id"`
	Name               string                 `json:"name"`
	Status             string                 `json:"status"`
	Region             string                 `json:"region"`
	ProviderCredID     string                 `json:"provider_cred_id"`
	ProviderResourceID string                 `json:"provider_resource_id"`
	Config             map[string]interface{} `json:"config"`
	ProviderData       map[string]interface{} `json:"provider_data"`
	CreatedAt          string                 `json:"created_at"`
	UpdatedAt          string                 `json:"updated_at"`
}

type Task struct {
	ID          string      `json:"id"`
	Status      string      `json:"status"` // pending | running | completed | failed
	Action      string      `json:"action"`
	Error       string      `json:"error"`
	Result      interface{} `json:"result"`
	CompletedAt *string     `json:"completed_at"`
}

type CreateInstanceRequest struct {
	ProviderCredID  string                 `json:"provider_cred_id"`
	Name            string                 `json:"name"`
	Region          string                 `json:"region,omitempty"`
	Size            string                 `json:"size,omitempty"`
	Image           string                 `json:"image,omitempty"`
	SSHKeys         []string               `json:"ssh_keys,omitempty"`
	ProviderOptions map[string]interface{} `json:"provider_options,omitempty"`
}

type CreateInstanceResponse struct {
	TaskID     string `json:"task_id"`
	ResourceID string `json:"resource_id"`
	Status     string `json:"status"`
}

type ProviderCred struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Type   string `json:"type"`
	Status string `json:"status"`
}

// --- API methods ---

func (c *StratumClient) CreateInstance(req CreateInstanceRequest) (*CreateInstanceResponse, error) {
	var resp CreateInstanceResponse
	if err := c.do("POST", "/v1/compute/instances", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *StratumClient) GetInstance(id string) (*Instance, error) {
	var inst Instance
	if err := c.do("GET", "/v1/compute/instances/"+id, nil, &inst); err != nil {
		return nil, err
	}
	return &inst, nil
}

func (c *StratumClient) DeleteInstance(id string) (*struct{ TaskID string `json:"task_id"` }, error) {
	var resp struct {
		TaskID string `json:"task_id"`
	}
	if err := c.do("DELETE", "/v1/compute/instances/"+id, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *StratumClient) InstanceAction(id, action string) (*struct{ TaskID string `json:"task_id"` }, error) {
	var resp struct {
		TaskID string `json:"task_id"`
	}
	body := map[string]string{"action": action}
	if err := c.do("POST", "/v1/compute/instances/"+id+"/actions", body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *StratumClient) GetTask(id string) (*Task, error) {
	var task Task
	if err := c.do("GET", "/v1/tasks/"+id, nil, &task); err != nil {
		return nil, err
	}
	return &task, nil
}

// WaitForTask polls the task until completed or failed (max 10 minutes).
func (c *StratumClient) WaitForTask(taskID string) (*Task, error) {
	deadline := time.Now().Add(10 * time.Minute)
	for time.Now().Before(deadline) {
		task, err := c.GetTask(taskID)
		if err != nil {
			return nil, err
		}
		switch task.Status {
		case "completed":
			return task, nil
		case "failed":
			return task, fmt.Errorf("task %s failed: %s", taskID, task.Error)
		}
		time.Sleep(3 * time.Second)
	}
	return nil, fmt.Errorf("timeout waiting for task %s", taskID)
}

func (c *StratumClient) ListProviderCreds() ([]ProviderCred, error) {
	var creds []ProviderCred
	if err := c.do("GET", "/v1/providers", nil, &creds); err != nil {
		return nil, err
	}
	return creds, nil
}

func (c *StratumClient) ListInstances(providerCredID string) ([]Instance, error) {
	path := "/v1/compute/instances"
	if providerCredID != "" {
		path += "?provider_cred_id=" + providerCredID
	}
	var instances []Instance
	if err := c.do("GET", path, nil, &instances); err != nil {
		return nil, err
	}
	return instances, nil
}

// --- Provider credential CRUD ---

func (c *StratumClient) CreateProvider(name, provType string, credentials map[string]interface{}) (*ProviderCredential, error) {
	body := map[string]interface{}{
		"name":        name,
		"type":        provType,
		"credentials": credentials,
	}
	var resp struct {
		Provider *ProviderCredential `json:"provider"`
	}
	// The API returns the provider directly (not wrapped)
	var direct ProviderCredential
	if err := c.do("POST", "/v1/providers", body, &direct); err != nil {
		return nil, err
	}
	if direct.ID != "" {
		return &direct, nil
	}
	if resp.Provider != nil {
		return resp.Provider, nil
	}
	return nil, fmt.Errorf("empty response from create provider")
}

func (c *StratumClient) GetProvider(id string) (*ProviderCredential, error) {
	var prov ProviderCredential
	if err := c.do("GET", "/v1/providers/"+id, nil, &prov); err != nil {
		return nil, err
	}
	return &prov, nil
}

func (c *StratumClient) UpdateProvider(id string, updates map[string]interface{}) (*ProviderCredential, error) {
	var prov ProviderCredential
	if err := c.do("PUT", "/v1/providers/"+id, updates, &prov); err != nil {
		return nil, err
	}
	return &prov, nil
}

func (c *StratumClient) DeleteProvider(id string) error {
	return c.do("DELETE", "/v1/providers/"+id, nil, nil)
}
