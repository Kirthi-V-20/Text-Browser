package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strings"

	"golang.org/x/net/html"
)

func main() {
	fmt.Println("Welcome to Go Text Browser!")
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("\nBrowser> ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "quit" || input == "exit" {
			break
		}
		if input == "" {
			continue
		}

		fetchAndParse(input)
	}
}

func fetchAndParse(rawUrl string) {
	if !strings.HasPrefix(rawUrl, "http://") && !strings.HasPrefix(rawUrl, "https://") {
		rawUrl = "https://" + rawUrl
	}

	resp, err := http.Get(rawUrl)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	doc, err := html.Parse(resp.Body)
	if err != nil {
		fmt.Printf("Error parsing HTML: %v\n", err)
		return
	}

	fmt.Println(strings.Repeat("-", 50))
	extractText(doc)
	fmt.Println("\n" + strings.Repeat("-", 50))
}

func extractText(n *html.Node) {
	if n.Type == html.ElementNode {
		switch n.Data {
		case "script", "style", "head", "noscript", "meta", "link":
			return
		}
	}

	if n.Type == html.TextNode {
		text := strings.TrimSpace(n.Data)
		if text != "" {
			fields := strings.Fields(text)
			fmt.Print(strings.Join(fields, " ") + " ")
		}
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		extractText(c)
	}

	if n.Type == html.ElementNode {
		switch n.Data {
		case "p", "br", "h1", "h2", "h3", "h4", "h5", "h6", "li", "div":
			fmt.Println()
		}
	}
}
