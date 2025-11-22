package main

import (
	"fmt"

	"github.com/Piyapornt/cinema/movie"
	"github.com/Piyapornt/cinema/ticket"
)

func init() {
	fmt.Println("init: main")
}

func main() {
	movieName := movie.FindName("tt4154796")
	fmt.Println(movieName)
	movie.Review(movieName, 8.4)
	ticket.BuyTicket(movieName)
}
