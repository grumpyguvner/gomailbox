package dovecot

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type DoveadmClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewDoveadmClient(baseURL, apiKey string) *DoveadmClient {
	return &DoveadmClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type DoveadmCommand struct {
	Cmd      string                 `json:"cmd"`
	User     string                 `json:"user,omitempty"`
	Mailbox  string                 `json:"mailbox,omitempty"`
	Flags    []string               `json:"flags,omitempty"`
	Message  string                 `json:"message,omitempty"`
	Query    []string               `json:"query,omitempty"`
	Fields   []string               `json:"fields,omitempty"`
	Search   []string               `json:"search,omitempty"`
}

type DoveadmRequest struct {
	Commands []DoveadmCommand `json:"commands"`
}

type DoveadmResponse struct {
	Results [][]map[string]interface{} `json:"results"`
	Errors  []string                   `json:"errors,omitempty"`
}

func (c *DoveadmClient) Execute(ctx context.Context, commands ...DoveadmCommand) (*DoveadmResponse, error) {
	req := DoveadmRequest{Commands: commands}
	
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}
	
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/doveadm/v1", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("doveadm returned status %d: %s", resp.StatusCode, string(body))
	}
	
	var doveadmResp DoveadmResponse
	if err := json.NewDecoder(resp.Body).Decode(&doveadmResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	
	if len(doveadmResp.Errors) > 0 {
		return nil, fmt.Errorf("doveadm errors: %v", doveadmResp.Errors)
	}
	
	return &doveadmResp, nil
}

func (c *DoveadmClient) CreateMailbox(ctx context.Context, user, mailbox string) error {
	cmd := DoveadmCommand{
		Cmd:     "mailbox create",
		User:    user,
		Mailbox: mailbox,
	}
	
	_, err := c.Execute(ctx, cmd)
	return err
}

func (c *DoveadmClient) SaveMessage(ctx context.Context, user, mailbox string, message string, flags []string) error {
	cmd := DoveadmCommand{
		Cmd:     "save",
		User:    user,
		Mailbox: mailbox,
		Flags:   flags,
		Message: message,
	}
	
	_, err := c.Execute(ctx, cmd)
	return err
}

func (c *DoveadmClient) Search(ctx context.Context, user string, query []string) (*DoveadmResponse, error) {
	cmd := DoveadmCommand{
		Cmd:   "search",
		User:  user,
		Query: query,
	}
	
	return c.Execute(ctx, cmd)
}

func (c *DoveadmClient) Fetch(ctx context.Context, user string, fields []string, search []string) (*DoveadmResponse, error) {
	cmd := DoveadmCommand{
		Cmd:    "fetch",
		User:   user,
		Fields: fields,
		Search: search,
	}
	
	return c.Execute(ctx, cmd)
}

func (c *DoveadmClient) QuotaRecalc(ctx context.Context, user string) error {
	cmd := DoveadmCommand{
		Cmd:  "quota recalc",
		User: user,
	}
	
	_, err := c.Execute(ctx, cmd)
	return err
}

func (c *DoveadmClient) QuotaGet(ctx context.Context, user string) (*DoveadmResponse, error) {
	cmd := DoveadmCommand{
		Cmd:  "quota get",
		User: user,
	}
	
	return c.Execute(ctx, cmd)
}

func (c *DoveadmClient) UserList(ctx context.Context, mask string) (*DoveadmResponse, error) {
	cmd := DoveadmCommand{
		Cmd:  "user list",
		User: mask,
	}
	
	return c.Execute(ctx, cmd)
}

func (c *DoveadmClient) Reload(ctx context.Context) error {
	cmd := DoveadmCommand{
		Cmd: "reload",
	}
	
	_, err := c.Execute(ctx, cmd)
	return err
}