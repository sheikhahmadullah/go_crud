package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

var albums = []album{
	{
		ID:     "1",
		Title:  "Blue Train",
		Artist: "John Coltrane",
		Price:  56.99,
	},
	{
		ID:     "2",
		Title:  "Jeru",
		Artist: "Gerry Mulligan",
		Price:  17.99,
	},
	{
		ID:     "3",
		Title:  "Sarah Vaughan and Clifford Brown",
		Artist: "Sarah Vaughan",
		Price:  39.99,
	},
	{
		ID:     "4",
		Title:  "Kind of Blue",
		Artist: "Miles Davis",
		Price:  49.99,
	},
	{
		ID:     "5",
		Title:  "Time Out",
		Artist: "Dave Brubeck",
		Price:  29.99,
	},
}

func main() {
	router := gin.Default()

	router.GET("/albums", getAlbums)
	router.POST("/addAlbums", postAlbums)
	router.GET("albums/:id", getAlbumsbyID)
	router.Run("localhost:8080")
}

func getAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, albums)
}

// postAlbums adds an album from JSON received in the request body.
func postAlbums(c *gin.Context) {
	var newAlbum album

	// Call BindJSON to bind the received JSON to
	// newAlbum.
	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	// Add the new album to the slice.
	albums = append(albums, newAlbum)
	c.IndentedJSON(http.StatusCreated, newAlbum)
}

func getAlbumsbyID(c *gin.Context) {
	id := c.Param("id")
	l := 0
	r := len(albums) - 1
	// instead of linear search i'm using binary search
	for l <= r {
		mid := l + (r-l)/2

		if albums[mid].ID == id {
			c.IndentedJSON(http.StatusFound, albums[mid])
			return
		} else if albums[mid].ID < id {
			l = mid + 1
		} else {
			r = mid - 1
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})

}
