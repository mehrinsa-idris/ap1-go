package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)

	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}

	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println("found:", b)
}

// fakeFinder is a test implementation of Finder.
type fakeFinder struct{}

func (fakeFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{
		ID:     id,
		Title:  "Test Book",
		Author: "Nobody",
		Year:   2000,
	}, nil
}

type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

type Member struct {
	ID    int
	Name  string
	Email string
}

func main() {
	// Member with field names
	m1 := Member{
		ID:    1,
		Name:  "Alex",
		Email: "alex@gmail.com",
	}

	// Zero value
	var m2 Member

	// Fill fields one by one
	m2.ID = 2
	m2.Name = "Sarah"
	m2.Email = "sarah@gmail.com"

	fmt.Printf("%+v\n", m1)
	fmt.Printf("%+v\n", m2)
	s := make([]int, 0, 3)

	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)

	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))
	c := catalog.New()
	scores := map[string]int{
		"aigerim": 0,
		"daniyar": 85,
	}

	names := []string{"aigerim", "daniyar", "timur"}

	for _, name := range names {
		score, ok := scores[name]

		if !ok {
			fmt.Println(name, "- no such student")
		} else if score == 0 {
			fmt.Println(name, "- score 0 (present)")
		} else {
			fmt.Println(name, "- score", score)
		}
	}
	books := []catalog.Book{
		{ID: 1, Title: "Book One", Year: 2022},
		{ID: 2, Title: "Book Two", Year: 2021},
		{ID: 3, Title: "Book Three", Year: 2022},
		{ID: 4, Title: "Book Four", Year: 2023},
		{ID: 5, Title: "Book Five", Year: 2022},
	}

	counts := make(map[int]int)

	for _, book := range books {
		counts[book.Year]++
	}

	fmt.Println("Books from 2022:", counts[2022])

	book1 := catalog.Book{
		ID:     1,
		Title:  "Learning Go",
		Author: "Jon Bodner",
		Year:   2024,
	}

	book2 := catalog.Book{
		ID:     2,
		Title:  "Go in Action",
		Author: "William Kennedy",
		Year:   2015,
	}

	// Add books
	fmt.Println("Adding books:")

	err := c.Add(book1)
	if err != nil {
		fmt.Println("Error:", err)
	}

	err = c.Add(book2)
	if err != nil {
		fmt.Println("Error:", err)
	}

	// Try to add a duplicate ID
	err = c.Add(book1)
	if errors.Is(err, catalog.ErrDuplicateID) {
		fmt.Println("Duplicate book ID!")
	}

	// Find a book
	fmt.Println("\nFinding book:")

	book, err := c.FindByID(1)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println(book)
	}

	// Find a missing book
	_, err = c.FindByID(99)
	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("Book not found!")
	}

	// Catalog information
	fmt.Println("\nCatalog length:", c.Len())
	fmt.Println("All books:", c.All())
	show(c, 2)
	show(c, 42)
	show(fakeFinder{}, 7)
	show(emptyFinder{}, 42)
}
