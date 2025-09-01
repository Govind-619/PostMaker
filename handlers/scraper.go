package handlers

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"postmaker/models"

	"github.com/PuerkitoBio/goquery"
	"github.com/gin-gonic/gin"
)

// Scraper handles web scraping functionality
type Scraper struct{}

// NewScraper creates a new scraper instance
func NewScraper() *Scraper {
	return &Scraper{}
}

// ScrapeWebPage extracts content from a webpage
func (s *Scraper) ScrapeWebPage(c *gin.Context) {
	var req models.ScrapeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ScrapeResponse{
			Success: false,
			Message: "Invalid request format",
		})
		return
	}

	// Validate URL
	if !isValidURL(req.URL) {
		c.JSON(http.StatusBadRequest, models.ScrapeResponse{
			Success: false,
			Message: "Invalid URL format",
		})
		return
	}

	// Fetch the webpage
	content, err := s.extractContent(req.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ScrapeResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to extract content: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, models.ScrapeResponse{
		Success: true,
		Message: "Content extracted successfully",
		Data:    content,
	})
}

// extractContent performs the actual content extraction
func (s *Scraper) extractContent(urlStr string) (*models.WebContent, error) {
	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Fetch the webpage
	resp, err := client.Get(urlStr)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch webpage: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP error: %d", resp.StatusCode)
	}

	// Parse HTML
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %v", err)
	}

	// Extract domain from URL
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %v", err)
	}

	content := &models.WebContent{
		URL:    urlStr,
		Domain: parsedURL.Host,
	}

	// Extract title
	content.Title = s.extractTitle(doc)

	// Extract description
	content.Description = s.extractDescription(doc)

	// Extract main content
	content.Content = s.extractMainContent(doc)

	// Extract author
	content.Author = s.extractAuthor(doc)

	// Extract published date
	content.PublishedAt = s.extractPublishedDate(doc)

	// Extract images
	content.Images = s.extractImages(doc, parsedURL)

	return content, nil
}

// extractTitle extracts the page title
func (s *Scraper) extractTitle(doc *goquery.Document) string {
	// Try different selectors for title
	selectors := []string{
		"h1",
		"title",
		"[property='og:title']",
		"[name='twitter:title']",
	}

	for _, selector := range selectors {
		if selector == "title" {
			title := doc.Find("title").Text()
			if title != "" {
				return strings.TrimSpace(title)
			}
		} else if strings.Contains(selector, "property") || strings.Contains(selector, "name") {
			content := doc.Find(selector).AttrOr("content", "")
			if content != "" {
				return strings.TrimSpace(content)
			}
		} else {
			title := doc.Find(selector).First().Text()
			if title != "" {
				return strings.TrimSpace(title)
			}
		}
	}

	return "Untitled"
}

// extractDescription extracts the page description
func (s *Scraper) extractDescription(doc *goquery.Document) string {
	selectors := []string{
		"[name='description']",
		"[property='og:description']",
		"[name='twitter:description']",
	}

	for _, selector := range selectors {
		content := doc.Find(selector).AttrOr("content", "")
		if content != "" {
			return strings.TrimSpace(content)
		}
	}

	return ""
}

// extractMainContent extracts the main article content
func (s *Scraper) extractMainContent(doc *goquery.Document) string {
	// Try different selectors for main content
	selectors := []string{
		"article",
		"[role='main']",
		".post-content",
		".article-content",
		".entry-content",
		".content",
		"main",
		".main-content",
		".page-content",
		"#content",
		".container",
		".wrapper",
	}

	for _, selector := range selectors {
		content := doc.Find(selector).First()
		if content.Length() > 0 {
			// Remove unwanted elements
			content.Find("script, style, nav, header, footer, aside, .advertisement, .ads, .menu, .navigation, .sidebar").Remove()

			text := content.Text()
			if len(text) > 100 { // Ensure we have substantial content
				return s.cleanText(text)
			}
		}
	}

	// Try to extract from specific content areas
	contentAreas := []string{
		"p", "div", "section", "h1", "h2", "h3", "h4", "h5", "h6",
	}

	var allText strings.Builder
	for _, area := range contentAreas {
		doc.Find(area).Each(func(i int, s *goquery.Selection) {
			text := strings.TrimSpace(s.Text())
			if len(text) > 20 && !s.HasClass("menu") && !s.HasClass("nav") && !s.HasClass("header") && !s.HasClass("footer") {
				allText.WriteString(text + " ")
			}
		})
	}

	// Fallback: extract from body, removing unwanted elements
	if allText.Len() < 100 {
		body := doc.Find("body")
		body.Find("script, style, nav, header, footer, aside, .advertisement, .ads, .menu, .navigation, .sidebar").Remove()
		bodyText := body.Text()
		if len(bodyText) > 100 {
			return s.cleanText(bodyText)
		}
	}

	return s.cleanText(allText.String())
}

// extractAuthor extracts the author information
func (s *Scraper) extractAuthor(doc *goquery.Document) string {
	selectors := []string{
		"[name='author']",
		"[property='article:author']",
		".author",
		".byline",
		"[rel='author']",
	}

	for _, selector := range selectors {
		if strings.Contains(selector, "name") || strings.Contains(selector, "property") {
			content := doc.Find(selector).AttrOr("content", "")
			if content != "" {
				return strings.TrimSpace(content)
			}
		} else {
			author := doc.Find(selector).First().Text()
			if author != "" {
				return strings.TrimSpace(author)
			}
		}
	}

	return ""
}

// extractPublishedDate extracts the published date
func (s *Scraper) extractPublishedDate(doc *goquery.Document) time.Time {
	selectors := []string{
		"[property='article:published_time']",
		"[name='article:published_time']",
		"time[datetime]",
		".published",
		".date",
	}

	for _, selector := range selectors {
		if strings.Contains(selector, "property") || strings.Contains(selector, "name") {
			content := doc.Find(selector).AttrOr("content", "")
			if content != "" {
				if t, err := time.Parse(time.RFC3339, content); err == nil {
					return t
				}
			}
		} else if strings.Contains(selector, "datetime") {
			datetime := doc.Find(selector).First().AttrOr("datetime", "")
			if datetime != "" {
				if t, err := time.Parse(time.RFC3339, datetime); err == nil {
					return t
				}
			}
		} else {
			dateText := doc.Find(selector).First().Text()
			if dateText != "" {
				// Try to parse common date formats
				formats := []string{
					"2006-01-02",
					"January 2, 2006",
					"Jan 2, 2006",
					"2006/01/02",
				}
				for _, format := range formats {
					if t, err := time.Parse(format, dateText); err == nil {
						return t
					}
				}
			}
		}
	}

	return time.Time{} // Return zero time if no date found
}

// extractImages extracts image URLs from the page
func (s *Scraper) extractImages(doc *goquery.Document, baseURL *url.URL) []string {
	var images []string

	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		src := s.AttrOr("src", "")
		if src != "" {
			// Convert relative URLs to absolute
			if strings.HasPrefix(src, "//") {
				src = baseURL.Scheme + ":" + src
			} else if strings.HasPrefix(src, "/") {
				src = baseURL.Scheme + "://" + baseURL.Host + src
			} else if !strings.HasPrefix(src, "http") {
				src = baseURL.Scheme + "://" + baseURL.Host + "/" + src
			}

			// Filter out very small images (likely icons)
			width := s.AttrOr("width", "")
			height := s.AttrOr("height", "")
			if width != "" && height != "" {
				// Skip very small images
				return
			}

			images = append(images, src)
		}
	})

	// Limit to first 5 images
	if len(images) > 5 {
		images = images[:5]
	}

	return images
}

// isValidURL validates if the provided string is a valid URL
func isValidURL(urlStr string) bool {
	parsedURL, err := url.Parse(urlStr)
	return err == nil && parsedURL.Scheme != "" && parsedURL.Host != ""
}

// cleanText removes extra whitespace and cleans up text
func (s *Scraper) cleanText(text string) string {
	// Remove extra whitespace
	re := regexp.MustCompile(`\s+`)
	text = re.ReplaceAllString(text, " ")

	// Remove leading/trailing whitespace
	text = strings.TrimSpace(text)

	return text
}
