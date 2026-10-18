package model

import "time"

type Article struct {
	ID          string
	Title       string
	URL         string
	Source      string
	PublishedAt time.Time
}
