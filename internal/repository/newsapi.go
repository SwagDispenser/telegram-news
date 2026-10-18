package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"telegram-news/internal/model"
)

type NewsAPIRepository struct {
	apiKey string
	client *http.Client
}

func NewNewsAPIRepository(apiKey string) *NewsAPIRepository {
	return &NewsAPIRepository{
		apiKey: apiKey,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type newsAPIResponse struct {
	Data []newsAPIArticle `json:"data"`
}

type newsAPIArticle struct {
	UUID        string    `json:"uuid"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	Source      string    `json:"source"`
	PublishedAt time.Time `json:"published_at"`
}

func (r *NewsAPIRepository) Latest(
	ctx context.Context,
) ([]model.Article, error) {
	params := url.Values{
		"api_token": {r.apiKey},
		"language":  {"en"},
		"limit":     {"3"},
	}

	endpoint := "https://api.thenewsapi.com/v1/news/all?" + params.Encode()

	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, endpoint, nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create news request: %w", err)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		if urlErr, ok := err.(*url.Error); ok {
			err = urlErr.Err
		}
		return nil, fmt.Errorf("fetch news: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"news API returned status %d", resp.StatusCode,
		)
	}

	var result newsAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode news response: %w", err)
	}

	articles := make([]model.Article, 0, len(result.Data))

	for _, item := range result.Data {
		articles = append(articles, model.Article{
			ID:          item.UUID,
			Title:       item.Title,
			URL:         item.URL,
			Source:      item.Source,
			PublishedAt: item.PublishedAt,
		})
	}

	return articles, nil
}
