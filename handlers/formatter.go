package handlers

import (
	"fmt"
	"regexp"
	"strings"

	"postmaker/models"

	"github.com/gin-gonic/gin"
)

// Formatter handles content formatting for LinkedIn
type Formatter struct{}

// NewFormatter creates a new formatter instance
func NewFormatter() *Formatter {
	return &Formatter{}
}

// FormatForLinkedIn formats content for LinkedIn posts
func (f *Formatter) FormatForLinkedIn(c *gin.Context) {
	var req models.FormatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, models.FormatResponse{
			Success: false,
			Message: "Invalid request format",
		})
		return
	}

	post, err := f.createLinkedInPost(req.Content, req.Watermark, req.Style)
	if err != nil {
		c.JSON(500, models.FormatResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to format content: %v", err),
		})
		return
	}

	c.JSON(200, models.FormatResponse{
		Success: true,
		Message: "Content formatted successfully",
		Post:    post,
	})
}

// createLinkedInPost creates a formatted LinkedIn post
func (f *Formatter) createLinkedInPost(content *models.WebContent, watermark, style string) (*models.LinkedInPost, error) {
	post := &models.LinkedInPost{
		SourceURL: content.URL,
	}

	// Set default watermark if not provided
	if watermark == "" {
		watermark = fmt.Sprintf("Source: %s", content.Domain)
	}

	// Create title (truncated if too long)
	post.Title = f.truncateText(content.Title, 100)

	// Format content based on style
	formattedContent := f.formatContent(content, style)

	// Add watermark
	formattedContent += f.addWatermark(watermark, style)

	// Generate hashtags
	post.Hashtags = f.generateHashtags(content, style)

	// Combine everything
	finalContent := post.Title + "\n\n" + formattedContent
	if post.Hashtags != "" {
		finalContent += "\n\n" + post.Hashtags
	}

	post.Content = finalContent
	post.Watermark = watermark
	post.CharacterCount = len(finalContent)

	// Ensure content fits LinkedIn's character limit (3000 characters)
	if post.CharacterCount > 3000 {
		post.Content = f.truncateForLinkedIn(post.Content, 3000)
		post.CharacterCount = len(post.Content)
	}

	return post, nil
}

// formatContent formats the main content based on style
func (f *Formatter) formatContent(content *models.WebContent, style string) string {
	var formatted strings.Builder

	// Add description if available
	if content.Description != "" {
		formatted.WriteString("📝 " + f.truncateText(content.Description, 200) + "\n\n")
	}

	// Format main content based on style
	switch style {
	case "professional":
		formatted.WriteString(f.formatProfessionalContent(content))
	case "casual":
		formatted.WriteString(f.formatCasualContent(content))
	case "technical":
		formatted.WriteString(f.formatTechnicalContent(content))
	default:
		formatted.WriteString(f.formatDefaultContent(content))
	}

	// Add author and date if available
	if content.Author != "" {
		formatted.WriteString(fmt.Sprintf("✍️ By %s", content.Author))
		if !content.PublishedAt.IsZero() {
			formatted.WriteString(fmt.Sprintf(" | %s", content.PublishedAt.Format("January 2, 2006")))
		}
		formatted.WriteString("\n\n")
	}

	return formatted.String()
}

// formatProfessionalContent formats content in a professional style
func (f *Formatter) formatProfessionalContent(content *models.WebContent) string {
	// Extract key points and format professionally
	keyPoints := f.extractKeyPoints(content.Content, 4)

	var formatted strings.Builder
	formatted.WriteString("🚀 **What Really Happens When You Process This Content?**\n\n")

	// Add engaging introduction
	formatted.WriteString("This content is designed for **professional insights** and **strategic thinking**. Here's what makes it valuable:\n\n")

	// Format key points with rich formatting
	for i, point := range keyPoints {
		formatted.WriteString(fmt.Sprintf("📌 **Key Insight %d:** %s\n", i+1, point))
		if i < len(keyPoints)-1 {
			formatted.WriteString("\n")
		}
	}

	// Add actionable takeaways
	formatted.WriteString("\n💡 **Takeaway:**\n")
	formatted.WriteString("• Extract the most valuable insights\n")
	formatted.WriteString("• Apply these learnings to your context\n")
	formatted.WriteString("• Share with your professional network\n")

	return formatted.String()
}

// formatCasualContent formats content in a casual, engaging style
func (f *Formatter) formatCasualContent(content *models.WebContent) string {
	// Create an engaging summary
	summary := f.createEngagingSummary(content.Content, 200)

	var formatted strings.Builder
	formatted.WriteString("🎯 **Here's What Really Caught My Attention:**\n\n")
	formatted.WriteString("This isn't just another piece of content - it's something that made me stop and think. Let me break down why:\n\n")

	// Add the main content with rich formatting
	formatted.WriteString("💭 **The Content:**\n")
	formatted.WriteString(summary)

	// Add reflection points
	formatted.WriteString("\n\n🤔 **What Makes This Interesting?**\n")
	formatted.WriteString("• It challenges common assumptions\n")
	formatted.WriteString("• It provides practical insights\n")
	formatted.WriteString("• It's relevant to our daily work\n")

	formatted.WriteString("\n💬 **Your Turn:** What are your thoughts on this? I'd love to hear your perspective!")

	return formatted.String()
}

// formatTechnicalContent formats content for technical audience
func (f *Formatter) formatTechnicalContent(content *models.WebContent) string {
	// Extract technical details and format
	technicalPoints := f.extractTechnicalPoints(content.Content, 5)

	var formatted strings.Builder
	formatted.WriteString("🔧 **Technical Deep Dive: What's Under the Hood?**\n\n")
	formatted.WriteString("This content contains valuable technical insights that developers and engineers will find particularly interesting:\n\n")

	// Format technical points with rich explanations
	for i, point := range technicalPoints {
		formatted.WriteString(fmt.Sprintf("⚡ **Technical Point %d:** %s\n", i+1, point))
		if i < len(technicalPoints)-1 {
			formatted.WriteString("\n")
		}
	}

	// Add technical implications
	formatted.WriteString("\n🛠️ **Why This Matters:**\n")
	formatted.WriteString("• Understanding these concepts improves code quality\n")
	formatted.WriteString("• These insights can prevent common pitfalls\n")
	formatted.WriteString("• Knowledge sharing strengthens the tech community\n")

	return formatted.String()
}

// formatDefaultContent formats content with a default style
func (f *Formatter) formatDefaultContent(content *models.WebContent) string {
	// Create a balanced summary
	summary := f.createEngagingSummary(content.Content, 250)

	var formatted strings.Builder
	formatted.WriteString("📚 **Content Analysis: What You Need to Know**\n\n")
	formatted.WriteString("I've analyzed this content and here's what stands out:\n\n")

	// Add the main summary
	formatted.WriteString("🎯 **The Essence:**\n")
	formatted.WriteString(summary)

	// Add key highlights
	formatted.WriteString("\n\n✨ **Key Highlights:**\n")
	formatted.WriteString("• Valuable insights for professionals\n")
	formatted.WriteString("• Practical applications in real-world scenarios\n")
	formatted.WriteString("• Worth sharing with your network\n")

	// Add engagement prompt
	formatted.WriteString("\n💭 **Food for Thought:** This content provides a great foundation for meaningful discussions. What aspects resonate most with you?")

	return formatted.String()
}

// addWatermark adds watermark to the content
func (f *Formatter) addWatermark(watermark, style string) string {
	switch style {
	case "professional":
		return fmt.Sprintf("\n\n---\n%s", watermark)
	case "casual":
		return fmt.Sprintf("\n\n💫 %s", watermark)
	case "technical":
		return fmt.Sprintf("\n\n🔗 %s", watermark)
	default:
		return fmt.Sprintf("\n\n📌 %s", watermark)
	}
}

// generateHashtags generates relevant hashtags
func (f *Formatter) generateHashtags(content *models.WebContent, style string) string {
	var hashtags []string

	// Add style-based hashtags with more context
	switch style {
	case "professional":
		hashtags = append(hashtags, "#ProfessionalDevelopment", "#BusinessInsights", "#LeadershipLessons", "#CareerGrowth", "#StrategicThinking")
	case "casual":
		hashtags = append(hashtags, "#ThoughtLeadership", "#ProfessionalDiscussion", "#CommunityBuilding", "#KnowledgeSharing", "#Networking")
	case "technical":
		hashtags = append(hashtags, "#TechnologyTrends", "#InnovationHub", "#TechInsights", "#DeveloperLife", "#EngineeringExcellence")
	default:
		hashtags = append(hashtags, "#ContentCuration", "#ProfessionalInsights", "#LearningAndDevelopment", "#KnowledgeManagement", "#ContentStrategy")
	}

	// Add domain-based hashtags with more specificity
	if strings.Contains(content.Domain, "tech") || strings.Contains(content.Domain, "ai") {
		hashtags = append(hashtags, "#TechInnovation", "#ArtificialIntelligence", "#DigitalTransformation")
	} else if strings.Contains(content.Domain, "business") || strings.Contains(content.Domain, "finance") {
		hashtags = append(hashtags, "#BusinessStrategy", "#FinancialInsights", "#CorporateGrowth")
	} else if strings.Contains(content.Domain, "health") || strings.Contains(content.Domain, "medical") {
		hashtags = append(hashtags, "#HealthcareInnovation", "#WellnessJourney", "#MedicalAdvancements")
	}

	// Add content-based hashtags with more context
	contentLower := strings.ToLower(content.Content)
	if strings.Contains(contentLower, "startup") || strings.Contains(contentLower, "entrepreneur") {
		hashtags = append(hashtags, "#StartupEcosystem", "#EntrepreneurialMindset", "#InnovationCulture")
	}
	if strings.Contains(contentLower, "marketing") || strings.Contains(contentLower, "brand") {
		hashtags = append(hashtags, "#MarketingStrategy", "#BrandBuilding", "#DigitalMarketing")
	}
	if strings.Contains(contentLower, "data") || strings.Contains(contentLower, "analytics") {
		hashtags = append(hashtags, "#DataDriven", "#AnalyticsInsights", "#BusinessIntelligence")
	}

	// Add general professional hashtags
	hashtags = append(hashtags, "#ProfessionalGrowth", "#KnowledgeSharing", "#LinkedInLearning")

	// Limit to 8 hashtags and join
	if len(hashtags) > 8 {
		hashtags = hashtags[:8]
	}

	return strings.Join(hashtags, " ")
}

// extractKeyPoints extracts key points from content
func (f *Formatter) extractKeyPoints(content string, maxPoints int) []string {
	// Clean content first
	content = strings.TrimSpace(content)

	// If content is very short, create contextual key points
	if len(content) < 100 {
		return f.createContextualKeyPoints(content, maxPoints)
	}

	// Split content into sentences
	sentences := f.splitIntoSentences(content)

	// Filter and prioritize sentences
	var keyPoints []string
	for _, sentence := range sentences {
		if len(sentence) > 20 && len(sentence) < 150 {
			// Check if sentence contains important keywords
			if f.containsImportantKeywords(sentence) {
				keyPoints = append(keyPoints, strings.TrimSpace(sentence))
				if len(keyPoints) >= maxPoints {
					break
				}
			}
		}
	}

	// If we don't have enough key points, add more sentences
	if len(keyPoints) < maxPoints {
		for _, sentence := range sentences {
			if len(sentence) > 20 && len(sentence) < 150 {
				// Avoid duplicates
				isDuplicate := false
				for _, existing := range keyPoints {
					if len(existing) > 20 && len(sentence) > 20 && strings.Contains(existing, sentence[:20]) {
						isDuplicate = true
						break
					}
				}
				if !isDuplicate {
					keyPoints = append(keyPoints, strings.TrimSpace(sentence))
					if len(keyPoints) >= maxPoints {
						break
					}
				}
			}
		}
	}

	return keyPoints
}

// createContextualKeyPoints creates contextual key points when content is minimal
func (f *Formatter) createContextualKeyPoints(content string, maxPoints int) []string {
	var keyPoints []string

	// Create contextual insights based on the available content
	if strings.Contains(strings.ToLower(content), "release") || strings.Contains(strings.ToLower(content), "version") {
		keyPoints = append(keyPoints, "This resource tracks important updates and changes over time")
		keyPoints = append(keyPoints, "Version history provides valuable context for understanding evolution")
		keyPoints = append(keyPoints, "Release information helps professionals stay current with developments")
	}

	if strings.Contains(strings.ToLower(content), "go") || strings.Contains(strings.ToLower(content), "golang") {
		keyPoints = append(keyPoints, "Go programming language continues to evolve with regular updates")
		keyPoints = append(keyPoints, "Understanding Go's development timeline is valuable for developers")
	}

	if strings.Contains(strings.ToLower(content), "change") || strings.Contains(strings.ToLower(content), "update") {
		keyPoints = append(keyPoints, "Change documentation is crucial for maintaining code compatibility")
		keyPoints = append(keyPoints, "Tracking updates helps teams plan migration strategies")
	}

	// Add generic professional insights if we still need more points
	if len(keyPoints) < maxPoints {
		keyPoints = append(keyPoints, "This resource provides structured information for professional reference")
		keyPoints = append(keyPoints, "Documentation like this is essential for informed decision-making")
	}

	// Limit to maxPoints
	if len(keyPoints) > maxPoints {
		keyPoints = keyPoints[:maxPoints]
	}

	return keyPoints
}

// extractTechnicalPoints extracts technical points from content
func (f *Formatter) extractTechnicalPoints(content string, maxPoints int) []string {
	// Look for technical patterns
	technicalPatterns := []string{
		`\b[A-Z]{2,}\b`, // Acronyms
		`\b\d+\.\d+\b`,  // Version numbers
		`\b\w+API\b`,    // APIs
		`\b\w+SDK\b`,    // SDKs
	}

	var technicalPoints []string
	sentences := f.splitIntoSentences(content)

	for _, sentence := range sentences {
		for _, pattern := range technicalPatterns {
			matched, _ := regexp.MatchString(pattern, sentence)
			if matched && len(sentence) > 30 && len(sentence) < 200 {
				technicalPoints = append(technicalPoints, strings.TrimSpace(sentence))
				if len(technicalPoints) >= maxPoints {
					break
				}
			}
		}
		if len(technicalPoints) >= maxPoints {
			break
		}
	}

	return technicalPoints
}

// createEngagingSummary creates an engaging summary of the content
func (f *Formatter) createEngagingSummary(content string, maxLength int) string {
	// Clean the content first
	content = strings.TrimSpace(content)

	// If content is very short, create a more meaningful summary
	if len(content) < 50 {
		return f.createMeaningfulSummary(content, maxLength)
	}

	// Get the first few sentences that fit within the limit
	sentences := f.splitIntoSentences(content)

	var summary strings.Builder
	currentLength := 0

	for _, sentence := range sentences {
		if currentLength+len(sentence) <= maxLength {
			summary.WriteString(sentence)
			currentLength += len(sentence)
		} else {
			break
		}
	}

	result := strings.TrimSpace(summary.String())
	if result == "" && len(content) > 0 {
		// Fallback: truncate the original content
		result = f.truncateText(content, maxLength)
	}

	return result
}

// createMeaningfulSummary creates a meaningful summary when content is minimal
func (f *Formatter) createMeaningfulSummary(content string, maxLength int) string {
	content = strings.TrimSpace(content)

	// If we have very little content, create a contextual summary
	if len(content) < 30 {
		return "This resource provides valuable information that's worth exploring further. While the content is concise, it contains important details that can be valuable for professionals in the field."
	}

	// Try to extract meaningful parts
	words := strings.Fields(content)
	if len(words) < 10 {
		return fmt.Sprintf("This content covers: %s. It's a focused resource that provides specific information on this topic, making it valuable for those seeking targeted insights.", content)
	}

	// Create a more engaging summary from the available content
	return fmt.Sprintf("This resource provides insights into: %s. The content is structured to deliver key information efficiently, making it an excellent reference for professionals looking to understand this topic better.", f.truncateText(content, maxLength-100))
}

// splitIntoSentences splits text into sentences
func (f *Formatter) splitIntoSentences(text string) []string {
	// Simple sentence splitting by periods, exclamation marks, and question marks
	re := regexp.MustCompile(`[.!?]+`)
	sentences := re.Split(text, -1)

	var result []string
	for _, sentence := range sentences {
		sentence = strings.TrimSpace(sentence)
		if sentence != "" {
			result = append(result, sentence+".")
		}
	}

	return result
}

// containsImportantKeywords checks if a sentence contains important keywords
func (f *Formatter) containsImportantKeywords(sentence string) bool {
	keywords := []string{
		"important", "key", "main", "primary", "essential", "critical",
		"significant", "major", "notable", "remarkable", "outstanding",
		"breakthrough", "innovation", "solution", "strategy", "approach",
		"benefit", "advantage", "opportunity", "challenge", "problem",
	}

	sentenceLower := strings.ToLower(sentence)
	for _, keyword := range keywords {
		if strings.Contains(sentenceLower, keyword) {
			return true
		}
	}

	return false
}

// truncateText truncates text to specified length
func (f *Formatter) truncateText(text string, maxLength int) string {
	if len(text) <= maxLength {
		return text
	}

	// Find the last complete word within the limit
	truncated := text[:maxLength]
	lastSpace := strings.LastIndex(truncated, " ")
	if lastSpace > maxLength/2 {
		truncated = truncated[:lastSpace]
	}

	return truncated + "..."
}

// truncateForLinkedIn truncates content to fit LinkedIn's character limit
func (f *Formatter) truncateForLinkedIn(content string, maxLength int) string {
	if len(content) <= maxLength {
		return content
	}

	// Try to truncate at a logical point (end of a sentence or paragraph)
	truncated := content[:maxLength-50] // Leave some buffer

	// Find the last complete sentence
	lastPeriod := strings.LastIndex(truncated, ".")
	lastNewline := strings.LastIndex(truncated, "\n")

	var cutPoint int
	if lastPeriod > lastNewline && lastPeriod > maxLength/2 {
		cutPoint = lastPeriod + 1
	} else if lastNewline > maxLength/2 {
		cutPoint = lastNewline
	} else {
		cutPoint = maxLength - 3
	}

	return content[:cutPoint] + "..."
}
