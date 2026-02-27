package gotify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type GotifyClient struct {
	ServerURL string
	AppToken  string
}

type GotifyMessage struct {
	Message  string `json:"message"`
	Title    string `json:"title,omitempty"`
	Priority int    `json:"priority,omitempty"`
	Extras   Extras `json:"extras,omitempty"`
}

type Extras struct {
	ClientDisplay struct {
		ContentType string `json:"contentType,omitempty"`
	} `json:"client::display,omitempty"`
}

func InitGotifyClient(serverURL string) {
	gotifyClient = NewGotifyClient(serverURL)
}

func NewGotifyClient(serverURL string) *GotifyClient {
	return &GotifyClient{
		ServerURL: serverURL,
	}
}

var gotifyClient *GotifyClient

func GetGotifyClient() *GotifyClient {
	return gotifyClient
}

// SendMessage sends a text message to Gotify
func (c *GotifyClient) SendMessage(message *GotifyMessage, appToken string) error {
	// Create the request body
	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %v", err)
	}

	// Create the request
	url := fmt.Sprintf("%s/message?token=%s", c.ServerURL, appToken)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}

	// Set the content type
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	// Check the response status
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("gotify request failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// SendMarkdownMessage sends a markdown-formatted message to Gotify
func (c *GotifyClient) SendMarkdownMessage(message *GotifyMessage, appToken string) error {
	msg := &GotifyMessage{
		Message:  message.Message,
		Title:    message.Title,
		Priority: message.Priority,
		Extras: Extras{
			ClientDisplay: struct {
				ContentType string `json:"contentType,omitempty"`
			}{
				ContentType: "text/markdown",
			},
		},
	}

	return c.SendMessage(msg, appToken)
}
