package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	openwebhands "openwebhands/sdk"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	client, err := openwebhands.New(ctx, openwebhands.Config{CDPURL: os.Getenv("CDP_URL")})
	if err != nil {
		log.Fatalf("create browser client: %v", err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			log.Printf("close browser client: %v", err)
		}
	}()

	url := "https://example.com"
	if len(os.Args) > 1 {
		url = os.Args[1]
	}
	if _, err := client.Navigate(ctx, url); err != nil {
		log.Fatalf("navigate to %s: %v", url, err)
	}

	page, err := client.Map(ctx)
	if err != nil {
		log.Fatalf("map page: %v", err)
	}
	fmt.Printf("%s — %d interactive controls\n", page.Title, len(page.Elements))
}
