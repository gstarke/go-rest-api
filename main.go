package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// album represents a music album
type album struct {
	ID     int     `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Year   int     `json:"year"`
	Price  float64 `json:"price"`
}

// albums slice to seed the database
var albums = []album{
	{ID: 1, Title: "Blue Train", Artist: "John Coltrane", Year: 2020, Price: 56.99},
	{ID: 2, Title: "Jeru", Artist: "Gerry Mulligan", Year: 2021, Price: 17.99},
	{ID: 3, Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Year: 2022, Price: 39.99},
}

func main() {
	router := gin.Default()
	router.GET("/albums", getAlbums)
	router.GET("/albums/:id", getAlbumByID)
	router.POST("/albums", postAlbum)
	router.GET("/image", getImage)	
	router.Run("localhost:8080")
}

// getImage serves a local PNG image file
func getImage(c *gin.Context) {
	imagePath := "images/dinner.jpg"
	c.File(imagePath)
}

// getAlbums retrieves all albums
func getAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, albums)
}

// postAlbum adds a new album
func postAlbum(c *gin.Context) {
	var newAlbum album
	if err := c.BindJSON(&newAlbum); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid album data"})
		return
	}
	albums = append(albums, newAlbum)
	c.IndentedJSON(http.StatusCreated, newAlbum)
}

// getAlbumByID locates the alubm whose ID value matches the id
// parameter sent by the client, then returns that album as a response.
func getAlbumByID(c *gin.Context) {
	id := c.Param("id")

	// Loop over the list of albums, looking for
	// an album whose ID value matches the parameter
	for _, album := range albums {
		if fmt.Sprintf("%d", album.ID) == id {
			c.IndentedJSON(http.StatusOK, album)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}
