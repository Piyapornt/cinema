// movie/movie.go

package movie

import (
	"fmt"
)

func init() {
	fmt.Println("init: movie")
}

func Review(name string, rating float64) {
	fmt.Printf("I reviewd %s and it's rating is %f\n", name, rating)
}
