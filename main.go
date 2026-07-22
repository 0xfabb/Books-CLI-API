package main

import (
	"flag"
	"fmt"
	"os"
)

type Book struct {
	Id       string `json:"id"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Price    string `json:"price"`
	Imageurl string `json:"image_url"`
}

func main() {

	getCmd := flag.NewFlagSet("get", flag.ExitOnError)
	getAll := getCmd.Bool("all", false, "List all books")
	flag.Parse()
	// genBook := Book{"12", "firstbook1", "author1", "2201", ""}
	// createBook(genBook)
	switch os.Args[1] {
	case "get":
		fmt.Println(os.Args[1])
		getBooks(getCmd, getAll)
	default:
		fmt.Println("Please provide get, update, update, delete commands")
		os.Exit(1)
	}
}
