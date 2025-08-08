package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/go-shiori/go-readability"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ReadURLArgs struct {
	URL    string `json:"url"`
	Format string `json:"format"`
}

type ReadURLResult struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	URL     string `json:"url"`
}

func readURLHandler(ctx context.Context, cc *mcp.ServerSession, params *mcp.CallToolParamsFor[ReadURLArgs]) (*mcp.CallToolResultFor[any], error) {
	args := params.Arguments

	if args.URL == "" {
		return nil, fmt.Errorf("URL is required")
	}

	parsedURL, err := url.Parse(args.URL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return nil, fmt.Errorf("only HTTP and HTTPS URLs are supported")
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	req, err := http.NewRequestWithContext(ctx, "GET", args.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Add("Accept", "text/html,application/xhtml+xml")
	req.Header.Add("Accept-Language", "en-US,en;q=0.9")
	// req.Header.Add("Accept-Encoding", "gzip, deflate")
	req.Header.Set("User-Agent", config.UserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch URL: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	article, err := readability.FromReader(bytes.NewReader(body), parsedURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse content: %w", err)
	}

	var content string
	switch args.Format {
	case "plain":
		content = fmt.Sprintf("Title: %s\n\n%s", article.Title, article.TextContent)
	case "markdown":
		fallthrough
	default:
		markdownContent, err := htmltomarkdown.ConvertString(article.Content)
		if err != nil {
			return nil, fmt.Errorf("failed to convert HTML to markdown: %w", err)
		}
		content = fmt.Sprintf("# %s\n\n%s", article.Title, markdownContent)
	}

	result := ReadURLResult{
		Title:   article.Title,
		Content: content,
		URL:     args.URL,
	}

	jsonResult, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal result: %w", err)
	}

	return &mcp.CallToolResultFor[any]{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(jsonResult),
			},
		},
	}, nil
}
