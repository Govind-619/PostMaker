package models

import "time"

// WebContent represents the extracted content from a webpage
type WebContent struct {
	URL         string    `json:"url"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Content     string    `json:"content"`
	Author      string    `json:"author"`
	PublishedAt time.Time `json:"published_at"`
	Images      []string  `json:"images"`
	Domain      string    `json:"domain"`
}

// LinkedInPost represents the formatted post for LinkedIn
type LinkedInPost struct {
	Title          string `json:"title"`
	Content        string `json:"content"`
	Hashtags       string `json:"hashtags"`
	Watermark      string `json:"watermark"`
	SourceURL      string `json:"source_url"`
	CharacterCount int    `json:"character_count"`
}

// ScrapeRequest represents the request to scrape a webpage
type ScrapeRequest struct {
	URL string `json:"url" binding:"required"`
}

// ScrapeResponse represents the response from scraping
type ScrapeResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    *WebContent `json:"data,omitempty"`
}

// FormatRequest represents the request to format content for LinkedIn
type FormatRequest struct {
	Content   *WebContent `json:"content" binding:"required"`
	Watermark string      `json:"watermark"`
	Style     string      `json:"style"` // "professional", "casual", "technical"
}

// FormatResponse represents the formatted LinkedIn post
type FormatResponse struct {
	Success bool          `json:"success"`
	Message string        `json:"message"`
	Post    *LinkedInPost `json:"post,omitempty"`
}
