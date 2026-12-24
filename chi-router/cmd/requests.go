package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type zincMatchQuery struct {
	SearchType string `json:"search_type"`
	Query      struct {
		Term      string `json:"term"`
		StartTime string `json:"start_time"`
		EndTime   string `json:"end_time"`
	} `json:"query"`
	From       int           `json:"from"`
	MaxResults int           `json:"max_results"`
	Source     []interface{} `json:"_source"`
}

func GetZincSearch(w http.ResponseWriter, r *http.Request) {
	baseURL, user, password, index, searchStart, searchEnd, err := ZincConfig()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	term := r.URL.Query().Get("term")
	from, err := parseNonNegativeInt(r.URL.Query().Get("from"), 0)
	if err != nil {
		http.Error(w, "from must be a non-negative integer", http.StatusBadRequest)
		return
	}
	maxResults, err := parseNonNegativeInt(r.URL.Query().Get("to"), 20)
	if err != nil {
		http.Error(w, "to must be a non-negative integer", http.StatusBadRequest)
		return
	}

	payload := zincMatchQuery{
		SearchType: "match",
		From:       from,
		MaxResults: maxResults,
		Source:     []interface{}{},
	}
	payload.Query.Term = term
	payload.Query.StartTime = searchStart
	payload.Query.EndTime = searchEnd

	query, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, "failed to encode search query", http.StatusInternalServerError)
		return
	}

	req, err := http.NewRequest("POST", baseURL+"/api/"+index+"/_search", strings.NewReader(string(query)))
	if err != nil {
		http.Error(w, "failed to create ZincSearch request", http.StatusInternalServerError)
		return
	}
	req.SetBasicAuth(user, password)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, "ZincSearch request failed", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	log.Println(resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "failed to read ZincSearch response", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	// ZincSearch 0.4 returns HTTP 500 with an empty body when `from` is past
	// the last hit. Treat that as an empty page so the UI can page cleanly.
	if resp.StatusCode != http.StatusOK || len(body) == 0 {
		if from > 0 {
			json.NewEncoder(w).Encode([]interface{}{})
			return
		}
		http.Error(w, "ZincSearch search failed", http.StatusBadGateway)
		return
	}

	var result Response
	if err := json.Unmarshal(body, &result); err != nil {
		fmt.Println("Can not unmarshal JSON")
		http.Error(w, "failed to parse ZincSearch response", http.StatusBadGateway)
		return
	}
	if result.Hits.Hits == nil {
		json.NewEncoder(w).Encode([]interface{}{})
		return
	}
	json.NewEncoder(w).Encode(result.Hits.Hits)
}

func parseNonNegativeInt(raw string, fallback int) (int, error) {
	if strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid integer")
	}
	return n, nil
}

// https://dev.to/billylkc/parse-json-api-response-in-go-10ng
// https://mholt.github.io/json-to-go/
type Response struct {
	Took     int  `json:"took"`
	TimedOut bool `json:"timed_out"`
	Shards   struct {
		Total      int `json:"total"`
		Successful int `json:"successful"`
		Skipped    int `json:"skipped"`
		Failed     int `json:"failed"`
	} `json:"_shards"`
	Hits struct {
		Total struct {
			Value int `json:"value"`
		} `json:"total"`
		MaxScore float64 `json:"max_score"`
		Hits     []struct {
			Index     string    `json:"_index"`
			Type      string    `json:"_type"`
			ID        string    `json:"_id"`
			Score     float64   `json:"_score"`
			Timestamp time.Time `json:"@timestamp"`
			Source    struct {
				ContentTransferEncoding string `json:"Content-Transfer-Encoding"`
				ContentType             string `json:"Content-Type"`
				Date                    string `json:"Date"`
				From                    string `json:"From"`
				Message                 string `json:"Message"`
				MessageID               string `json:"Message-ID"`
				MimeVersion             string `json:"Mime-Version"`
				Subject                 string `json:"Subject"`
				To                      string `json:"To"`
				XFileName               string `json:"X-FileName"`
				XFolder                 string `json:"X-Folder"`
				XFrom                   string `json:"X-From"`
				XOrigin                 string `json:"X-Origin"`
				XTo                     string `json:"X-To"`
				XBcc                    string `json:"X-bcc"`
				XCc                     string `json:"X-cc"`
			} `json:"_source"`
		} `json:"hits"`
	} `json:"hits"`
}
