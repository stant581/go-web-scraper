package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gocolly/colly"
)

func main() {
	defer fmt.Println("This will be printed last.")
	fmt.Println("Hello, World!")
	response, err := http.Get("https://www.amazon.com")
	if err != nil {
		log.Fatal(err)
	} else {
		log.Println("Successfully fetched the URL.")
		log.Println("Response Body in HTML:", response.Body)
	}

	c := colly.NewCollector(
		colly.AllowedDomains("www.amazon.com"),
	)

	c.OnResponse(func(r *colly.Response) {
		fmt.Printf("Response Body: %s\n", string(r.Body))
	})
	defer response.Body.Close()

	c.Visit("https://www.amazon.com")
}
