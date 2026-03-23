package main

import (
	"cmp"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"

	"github.com/gocolly/colly/v2"
)

type Book struct {
	Title string
	Price string
}

func main() {
	c := colly.NewCollector(
		colly.AllowedDomains("books.toscrape.com"),
	)
	var (
		books      []Book
		totalPrice float64
	)

	c.OnHTML(".product_pod", func(e *colly.HTMLElement) {
		book := Book{
			Title: e.ChildText("h3 a"),
			Price: e.ChildText(".price_color"),
		}
		books = append(books, book)
	})

	c.OnHTML(".next a", func(e *colly.HTMLElement) {
		nextURL := e.Attr("href")
		c.Visit(e.Request.AbsoluteURL(nextURL))
	})

	c.OnError(func(r *colly.Response, err error) {
		log.Printf("Access Error: %v, Error: %v", r.Request.URL, err)
	})

	fmt.Println("Started Crawling")
	c.Visit("http://books.toscrape.com/")

	if len(books) > 0 {
		cheapest := slices.MinFunc(books, func(a, b Book) int {
			return cmp.Compare(parsePrice(a.Price), parsePrice(b.Price))
		})
		fmt.Println("Lowest Price: %d\n", cheapest.Price)
		fmt.Println("Cheapest Book: %d\n", cheapest.Title)

		highest := slices.MaxFunc(books, func(a, b Book) int {
			return cmp.Compare(parsePrice(a.Price), parsePrice(b.Price))
		})
		fmt.Println("Highest Price: %d\n", highest.Price)
		fmt.Println("Most Expensive Book: %d\n", highest.Title)

		for _, p := range books {
			totalPrice += parsePrice(p.Price)
		}

		avgPrice := totalPrice / float64(len(books))
		fmt.Println("Average Price: %d\n", avgPrice)
		fmt.Println("Total Books: %d\n", len(books))
	}

}

func parsePrice(priceStr string) float64 {
	trimmed := strings.TrimPrefix(priceStr, "£")
	p, _ :=
		strconv.ParseFloat(trimmed, 64)
	return p

}
