package linear

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Ticket struct {
	ID    string
	Title string
	URL   string
}

type graphqlRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

type graphqlResponse struct {
	Data struct {
		Issue struct {
			ID  string `json:"id"`
			Title string `json:"title"`
			URL   string `json:"url"`
		} `json:"issue"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

func FetchTicket(apiKey, ticketID string) (*Ticket, error) {
	query := `query($id: String!) { issue(id: $id) { id title url } }`
	body, _ := json.Marshal(graphqlRequest{
		Query:     query,
		Variables: map[string]any{"id": ticketID},
	})

	req, err := http.NewRequest("POST", "https://api.linear.app/graphql", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	var gr graphqlResponse
	if err := json.Unmarshal(data, &gr); err != nil {
		return nil, err
	}
	if len(gr.Errors) > 0 {
		return nil, fmt.Errorf("linear: %s", gr.Errors[0].Message)
	}
	if gr.Data.Issue.ID == "" {
		return nil, fmt.Errorf("ticket not found: %s", ticketID)
	}
	return &Ticket{
		ID:    gr.Data.Issue.ID,
		Title: gr.Data.Issue.Title,
		URL:   gr.Data.Issue.URL,
	}, nil
}

func TestKey(apiKey string) error {
	body, _ := json.Marshal(graphqlRequest{Query: `{ viewer { id } }`})
	req, _ := http.NewRequest("POST", "https://api.linear.app/graphql", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", apiKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("linear: unexpected status %d", resp.StatusCode)
	}
	return nil
}
