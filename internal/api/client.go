package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type MinesResponse struct {
	Servers map[string][]MineInfo `json:"servers"`
	Updated time.Time             `json:"updated"`
}

type MineInfo struct {
	ServerRuName     string `json:"server-ru-name"`
	MineName         string `json:"mine-name"`
	MineRarity       string `json:"mine-rarity"`
	NextMineRarity   string `json:"next-mine-rarity"`
	ResetSecondsLeft int64  `json:"reset-seconds-left"`
}

type EventsResponse struct {
	Events  []EventItem `json:"events"`
	Updated time.Time   `json:"updated"`
}

type EventItem struct {
	Server string        `json:"server"`
	Events []EventMeta  `json:"events"`
}

type EventMeta struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	StartAt  int64  `json:"startAt"`
	EndAt    int64  `json:"endAt"`
	Duration int64  `json:"duration"`
	Server   string `json:"server"`
}

type SubscribeRequest struct {
	UserID    int64  `json:"user_id"`
	Platform  string `json:"platform"`
	Server    string `json:"server"`
	EventType string `json:"event_type"`
}

func (c *Client) GetMines(server string) (*MinesResponse, error) {
	url := fmt.Sprintf("%s/api/mines?server=%s", c.baseURL, server)
	var resp MinesResponse
	if err := c.get(url, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetEvents(server string) (*EventsResponse, error) {
	url := fmt.Sprintf("%s/api/events?server=%s", c.baseURL, server)
	var resp EventsResponse
	if err := c.get(url, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) Subscribe(userID int64, server, eventType string) error {
	req := SubscribeRequest{
		UserID:    userID,
		Platform:  "telegram",
		Server:    server,
		EventType: eventType,
	}
	return c.post(c.baseURL+"/api/subscribe", req)
}

func (c *Client) Unsubscribe(userID int64, server, eventType string) error {
	req := SubscribeRequest{
		UserID:    userID,
		Platform:  "telegram",
		Server:    server,
		EventType: eventType,
	}
	return c.post(c.baseURL+"/api/unsubscribe", req)
}

func (c *Client) GetSubscriptions(userID int64) ([]map[string]interface{}, error) {
	url := fmt.Sprintf("%s/api/subscriptions?user_id=%d&platform=telegram", c.baseURL, userID)
	var resp struct {
		Subscriptions []map[string]interface{} `json:"subscriptions"`
	}
	if err := c.get(url, &resp); err != nil {
		return nil, err
	}
	return resp.Subscriptions, nil
}

func (c *Client) get(url string, target interface{}) error {
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, target)
}

func (c *Client) post(url string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}
