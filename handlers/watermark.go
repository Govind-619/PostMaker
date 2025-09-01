package handlers

import (
	"fmt"
	"strings"
	"time"

	"postmaker/models"

	"github.com/gin-gonic/gin"
)

// Watermark handles watermark functionality
type Watermark struct{}

// NewWatermark creates a new watermark instance
func NewWatermark() *Watermark {
	return &Watermark{}
}

// WatermarkRequest represents a request to add watermark
type WatermarkRequest struct {
	Content   string `json:"content" binding:"required"`
	Watermark string `json:"watermark" binding:"required"`
	Style     string `json:"style"`    // "text", "image", "signature"
	Position  string `json:"position"` // "bottom", "top", "inline"
}

// WatermarkResponse represents the response with watermarked content
type WatermarkResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Content string `json:"content,omitempty"`
}

// AddWatermark adds watermark to content
func (w *Watermark) AddWatermark(c *gin.Context) {
	var req WatermarkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, WatermarkResponse{
			Success: false,
			Message: "Invalid request format",
		})
		return
	}

	watermarkedContent, err := w.applyWatermark(req.Content, req.Watermark, req.Style, req.Position)
	if err != nil {
		c.JSON(500, WatermarkResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to add watermark: %v", err),
		})
		return
	}

	c.JSON(200, WatermarkResponse{
		Success: true,
		Message: "Watermark added successfully",
		Content: watermarkedContent,
	})
}

// applyWatermark applies watermark to content based on style and position
func (w *Watermark) applyWatermark(content, watermark, style, position string) (string, error) {
	switch style {
	case "text":
		return w.applyTextWatermark(content, watermark, position)
	case "signature":
		return w.applySignatureWatermark(content, watermark, position)
	case "image":
		return w.applyImageWatermark(content, watermark, position)
	default:
		return w.applyTextWatermark(content, watermark, position)
	}
}

// applyTextWatermark applies a text-based watermark
func (w *Watermark) applyTextWatermark(content, watermark, position string) (string, error) {
	formattedWatermark := w.formatTextWatermark(watermark)

	switch position {
	case "top":
		return formattedWatermark + "\n\n" + content, nil
	case "bottom":
		return content + "\n\n" + formattedWatermark, nil
	case "inline":
		return w.insertInlineWatermark(content, formattedWatermark), nil
	default:
		return content + "\n\n" + formattedWatermark, nil
	}
}

// applySignatureWatermark applies a signature-style watermark
func (w *Watermark) applySignatureWatermark(content, watermark, position string) (string, error) {
	signature := w.createSignature(watermark)

	switch position {
	case "top":
		return signature + "\n\n" + content, nil
	case "bottom":
		return content + "\n\n" + signature, nil
	case "inline":
		return w.insertInlineWatermark(content, signature), nil
	default:
		return content + "\n\n" + signature, nil
	}
}

// applyImageWatermark applies an image-based watermark (placeholder for now)
func (w *Watermark) applyImageWatermark(content, watermark, position string) (string, error) {
	// For now, we'll use text representation of image watermark
	imageWatermark := fmt.Sprintf("🖼️ [Image: %s]", watermark)

	switch position {
	case "top":
		return imageWatermark + "\n\n" + content, nil
	case "bottom":
		return content + "\n\n" + imageWatermark, nil
	case "inline":
		return w.insertInlineWatermark(content, imageWatermark), nil
	default:
		return content + "\n\n" + imageWatermark, nil
	}
}

// formatTextWatermark formats a text watermark
func (w *Watermark) formatTextWatermark(watermark string) string {
	// Add visual separators and formatting
	separator := strings.Repeat("─", 40)
	return fmt.Sprintf("%s\n🔗 **Source Attribution:** %s\n%s", separator, watermark, separator)
}

// createSignature creates a signature-style watermark
func (w *Watermark) createSignature(watermark string) string {
	timestamp := time.Now().Format("January 2, 2006 at 3:04 PM")
	return fmt.Sprintf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n✍️ **Curated by:** %s\n📅 **Processed on:** %s\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━", watermark, timestamp)
}

// insertInlineWatermark inserts watermark inline within content
func (w *Watermark) insertInlineWatermark(content, watermark string) string {
	// Find a good place to insert the watermark (middle of content)
	contentLength := len(content)
	if contentLength < 100 {
		return content + "\n\n" + watermark
	}

	// Find the middle point
	middle := contentLength / 2

	// Look for a good break point (end of sentence or paragraph)
	bestBreak := middle
	for i := middle; i < contentLength && i < middle+100; i++ {
		if content[i] == '.' || content[i] == '\n' {
			bestBreak = i + 1
			break
		}
	}

	// Insert watermark at the break point
	return content[:bestBreak] + "\n\n" + watermark + "\n\n" + content[bestBreak:]
}

// GenerateWatermark generates a watermark based on content metadata
func (w *Watermark) GenerateWatermark(content *models.WebContent, customText string) string {
	if customText != "" {
		return customText
	}

	// Generate watermark based on content
	var watermark strings.Builder

	// Add source domain
	watermark.WriteString(fmt.Sprintf("Source: %s", content.Domain))

	// Add author if available
	if content.Author != "" {
		watermark.WriteString(fmt.Sprintf(" | Author: %s", content.Author))
	}

	// Add date if available
	if !content.PublishedAt.IsZero() {
		watermark.WriteString(fmt.Sprintf(" | %s", content.PublishedAt.Format("Jan 2, 2006")))
	}

	return watermark.String()
}

// CreateBrandedWatermark creates a branded watermark
func (w *Watermark) CreateBrandedWatermark(brandName, website string) string {
	var watermark strings.Builder

	watermark.WriteString("📌 ")
	watermark.WriteString(brandName)

	if website != "" {
		watermark.WriteString(fmt.Sprintf(" | %s", website))
	}

	watermark.WriteString(" | PostMaker")

	return watermark.String()
}

// ValidateWatermark validates watermark content
func (w *Watermark) ValidateWatermark(watermark string) error {
	if len(watermark) == 0 {
		return fmt.Errorf("watermark cannot be empty")
	}

	if len(watermark) > 200 {
		return fmt.Errorf("watermark too long (max 200 characters)")
	}

	// Check for potentially problematic characters
	problematicChars := []string{"<", ">", "&", "\"", "'"}
	for _, char := range problematicChars {
		if strings.Contains(watermark, char) {
			return fmt.Errorf("watermark contains invalid character: %s", char)
		}
	}

	return nil
}

// GetWatermarkStyles returns available watermark styles
func (w *Watermark) GetWatermarkStyles(c *gin.Context) {
	styles := map[string]interface{}{
		"text": map[string]string{
			"name":        "Text Watermark",
			"description": "Simple text-based watermark with separators",
			"example":     "─────────────────\n📌 Source: example.com\n─────────────────",
		},
		"signature": map[string]string{
			"name":        "Signature Style",
			"description": "Signature-style watermark with timestamp",
			"example":     "─\n✍️ Your Brand\n📅 2024-01-15 14:30",
		},
		"image": map[string]string{
			"name":        "Image Watermark",
			"description": "Image-based watermark (text representation)",
			"example":     "🖼️ [Image: Your Logo]",
		},
	}

	positions := map[string]string{
		"top":    "Add watermark at the top of content",
		"bottom": "Add watermark at the bottom of content",
		"inline": "Insert watermark inline within content",
	}

	c.JSON(200, gin.H{
		"success":   true,
		"styles":    styles,
		"positions": positions,
	})
}
