# PostMaker 🚀

A powerful Go-based web application that extracts content from webpages and formats it for LinkedIn posts using AI (OpenRouter) with professional watermarks.

## Features

- **Smart Web Scraping**: Extract content from any webpage with intelligent parsing
- **AI-Powered LinkedIn Posts**: Uses OpenRouter (OpenAI-compatible) to generate engaging posts
- **Multiple Formatting Styles**: Professional, Casual, Technical
- **Modern Web Interface**: Clean, responsive UI built with Bootstrap
- **Copy-to-Clipboard**: Easily copy the generated post
- **.env Support**: Securely store your API keys

## Quick Start

### Prerequisites

- Go 1.21 or higher
- Internet connection for web scraping and AI
- [OpenRouter API key](https://openrouter.ai/)

### Installation

1. **Clone or download the project**
   ```bash
   git clone <repository-url>
   cd PostMaker
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Set up your .env file**
   - Create a `.env` file in the project root:
     ```env
     OPENROUTER_API_KEY=your-openrouter-key-here
     ```

4. **Run the application**
   ```bash
   go run main.go
   ```

5. **Open your browser**
   Navigate to `http://localhost:8080`

## Usage

### Web Interface

1. **Enter a webpage URL** and select your preferred style
2. **Click "Create LinkedIn Post"**
3. **Wait for the AI to generate your post**
4. **Copy**: Use the copy button to copy the formatted content

### API Endpoint

#### Generate LinkedIn Post with AI
```bash
POST /api/v1/openai-linkedin
Content-Type: application/json

{
  "url": "https://example.com/article",
  "style": "professional" // or "casual", "technical"
}
```

**Response:**
```json
{
  "success": true,
  "post": "...AI-generated LinkedIn post..."
}
```

## Environment Variables

- `OPENROUTER_API_KEY`: Your OpenRouter API key (stored in `.env`, never commit this to git)

## Project Structure

```
PostMaker/
├── main.go                 # Application entry point
├── go.mod                  # Go modules
├── handlers/               # HTTP handlers
│   ├── scraper.go         # Web scraping logic
│   ├── formatter.go       # Content formatting
│   ├── openai.go          # OpenRouter AI integration
│   └── watermark.go       # Watermark functionality
├── models/                 # Data structures
│   └── content.go         # Content models
├── templates/              # HTML templates
│   └── index.html         # Main web interface
├── .env                    # Environment variables (not committed)
├── .gitignore              # Git ignore rules
└── README.md               # This file
```

## Dependencies

- **Gin**: Web framework for Go
- **GoQuery**: HTML parsing and manipulation
- **OpenRouter**: AI completions (OpenAI-compatible)
- **godotenv**: Loads environment variables from `.env`

## Configuration

- The application runs on port 8080 by default. You can modify this in `main.go`:
  ```go
  r.Run(":8080") // Change port here
  ```
- Store your API key in `.env` and never commit it to git.

## Development

- Add new handlers in `handlers/`
- Add new models in `models/`
- Add new routes in `main.go`

## Deployment

### Build for Production
```bash
go build -o postmaker main.go
```

### Docker (Optional)
See the included Dockerfile for containerization.

## Security
- **Never commit your `.env` file or API keys to git.**
- `.gitignore` is set up to protect secrets.

## License

This project is open source and available under the MIT License.

---

**Made with ❤️ using Go and OpenRouter AI**
