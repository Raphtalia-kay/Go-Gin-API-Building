package main
import (
	
	"strconv"
	"github.com/gin-gonic/gin"
)

type Bookmark struct {
	ID    int `json:"id"`
	Title string `json:"title" binding:"required"`
	URL   string `json:"url" binding:"required,url"`
}

// in-memory lists ( store in RAM)
var bookmarks = []Bookmark{}
var nextID = 1


func main(){
	 router := gin.Default()

	//  Read all bookmarks
	router.GET("/bookmarks", func(c *gin.Context) {
		c.JSON(200, bookmarks)
	})

	// Read one bookmark
	router.GET("/bookmarks/:id", func(c *gin.Context) {
		id , _ := strconv.Atoi(c.Param("id"))

		for _, b := range bookmarks {
			if b.ID == id {
				c.JSON(200, b)
				return
			}
		}
		c.JSON(404, gin.H{"error": "Bookmark not found"})
	})

	// Update a bookmark
	router.PUT("/bookmarks/:id", func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))
		var updated Bookmark
		if err := c.ShouldBindJSON(&updated); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		for i, b := range bookmarks {
			if b.ID == id {
				updated.ID = id
				bookmarks[i] = updated
				c.JSON(200, updated)
				return
			}
		}
		c.JSON(404, gin.H{"error": "Bookmark not found"})

	})

	// Delete a bookmark
	router.DELETE("/bookmarks/:id", func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))
		for i, b := range bookmarks {
			if b.ID == id {
				bookmarks = append(bookmarks[:i], bookmarks[i+1:]...)
				c.JSON(200, gin.H{"message": "Bookmark deleted"})
				return
			}
		}
		c.JSON(404, gin.H{"error": "Bookmark not found"})
	})

	
	// Create a new bookmark
	 router.POST("/bookmarks", func(c *gin.Context) {
		var newBookmark Bookmark
		if err := c.ShouldBindJSON(&newBookmark); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		newBookmark.ID = nextID
		nextID++
		bookmarks = append(bookmarks, newBookmark)
		c.JSON(201, newBookmark)
	 })




	 err := router.Run(":8080")
	 if err != nil {
		println("Error starting server:", err)
	 }
}