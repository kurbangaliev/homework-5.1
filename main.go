package main

import "fmt"

type Book struct {
	Title  string
	Author string
	Year   int
}

func (b Book) GetInfo() string {
	return fmt.Sprintf("\"%s\" by %s, %d", b.Title, b.Author, b.Year)
}

func main() {
	harryPotter1 := Book{
		Title:  "Harry Potter and the Philosopher's Stone",
		Author: "Joanne Rowling",
		Year:   1997,
	}

	harryPotter2 := Book{
		Title:  "Harry Potter and the Chamber of Secrets",
		Author: "Joanne Rowling",
		Year:   1998,
	}

	harryPotter3 := Book{
		Title:  "Harry Potter and the Prisoner of Azkaban",
		Author: "Joanne Rowling",
		Year:   1999,
	}

	harryPotter4 := Book{
		Title:  "Harry Potter and the Goblet of Fire",
		Author: "Joanne Rowling",
		Year:   2000,
	}

	harryPotter5 := Book{
		Title:  "Harry Potter and the Order of the Phoenix",
		Author: "Joanne Rowling",
		Year:   2003,
	}

	harryPotter6 := Book{
		Title:  "Harry Potter and the Half-Blood Prince",
		Author: "Joanne Rowling",
		Year:   2005,
	}

	harryPotter7 := Book{
		Title:  "Harry Potter and the Deathly Hallows",
		Author: "Joanne Rowling",
		Year:   2007,
	}

	fmt.Println(harryPotter1.GetInfo())
	fmt.Println(harryPotter2.GetInfo())
	fmt.Println(harryPotter3.GetInfo())
	fmt.Println(harryPotter4.GetInfo())
	fmt.Println(harryPotter5.GetInfo())
	fmt.Println(harryPotter6.GetInfo())
	fmt.Println(harryPotter7.GetInfo())
}
