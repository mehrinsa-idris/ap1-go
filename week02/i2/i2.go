package main

import (
	"catalogapp/catalog"
	"fmt"
)

// Group books by author.
func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	result := make(map[string][]catalog.Book)

	for _, book := range books {
		result[book.Author] = append(result[book.Author], book)
	}

	return result
}

func main() {
	books := []catalog.Book{
		{ID: 1, Title: "Learning Go", Author: "Jon Bodner", Year: 2024},
		{ID: 2, Title: "Go in Action", Author: "William Kennedy", Year: 2015},
		{ID: 3, Title: "Go Advanced", Author: "Jon Bodner", Year: 2023},
	}

	groups := byAuthor(books)

	for _, book := range groups["Jon Bodner"] {
		fmt.Println(book.Title)
	}
}
