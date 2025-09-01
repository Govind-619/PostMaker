package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

type OpenAIRequest struct {
	Content string `json:"content" binding:"required"`
}

type OpenAIResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Post    string `json:"post,omitempty"`
}

func GenerateLinkedInPostWithOpenAI(c *gin.Context) {
	var req OpenAIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, OpenAIResponse{Success: false, Message: "Invalid request"})
		return
	}

	post, err := callOpenAI(req.Content)
	if err != nil {
		c.JSON(500, OpenAIResponse{Success: false, Message: err.Error()})
		return
	}

	c.JSON(200, OpenAIResponse{Success: true, Message: "Post generated", Post: post})
}

func callOpenAI(content string) (string, error) {
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	prompt := fmt.Sprintf(`Write a LinkedIn post in an engaging, illustrative, and professional style. Use emojis, bullet points, and a call to action. Summarize the following content:

%s
`, content)

	payload := map[string]interface{}{
		"model": "openai/gpt-3.5-turbo", // You can use other OpenRouter models if you want
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"max_tokens":  500,
		"temperature": 0.8,
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("HTTP-Referer", "https://yourdomain.com") // Optional, but recommended by OpenRouter
	req.Header.Set("X-Title", "PostMaker")                   // Optional, for tracking

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error struct {
			Message string `json:"message"`
			Type    string `json:"type"`
		} `json:"error"`
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	json.Unmarshal(bodyBytes, &result)

	// Print the raw response for debugging
	fmt.Println("OpenRouter raw response:", string(bodyBytes))

	if result.Error.Message != "" {
		return "", fmt.Errorf("OpenRouter error: %s", result.Error.Message)
	}
	if len(result.Choices) > 0 {
		return result.Choices[0].Message.Content, nil
	}
	return "", fmt.Errorf("no response from OpenRouter")
}

type OpenAIGenerateRequest struct {
	URL   string `json:"url" binding:"required"`
	Style string `json:"style" binding:"required"`
}

func GenerateLinkedInPostFromURL(c *gin.Context) {
	var req OpenAIGenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"success": false, "message": "Invalid request"})
		return
	}

	// Scrape and clean content
	scraper := NewScraper()
	content, err := scraper.extractContent(req.URL)
	if err != nil {
		c.JSON(500, gin.H{"success": false, "message": "Failed to extract content"})
		return
	}

	// Build style-specific prompt
	prompt := buildStylePrompt(req.Style, content.Title, content.Content)

	// Call OpenAI
	post, err := callOpenAI(prompt)
	if err != nil {
		c.JSON(500, gin.H{"success": false, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"success": true, "post": post})
}

func buildStylePrompt(style, title, content string) string {
	base := fmt.Sprintf("Title: %s\n\nContent: %s\n\n", title, content)
	switch style {
	case "professional":
		return "Write a LinkedIn post in a professional, insightful style. Use bullet points, emojis, and a call to action. " + base
	case "casual":
		return "Write a LinkedIn post in a casual, friendly style. Use emojis, conversational tone, and end with a question. " + base
	case "technical":
		return "Write a LinkedIn post for a technical audience. Highlight key technical points, use bullet points and relevant emojis. " + base
	default:
		return "Write a LinkedIn post summarizing the following content. Use an engaging style, emojis, and bullet points. " + base
	}
}
