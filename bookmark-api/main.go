package main
import (
	"strings"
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

	//  GET endpoint to retrieve all bookmarks
	 router.GET("/", func(c *gin.Context) {
		 c.JSON(200, gin.H{
			 "message": "Welcome to the Bookmark API" })
	 })

	 // GET endpoint to retrieve one bookmark by name

	 router.GET("/hello/:name", func(c *gin.Context) {
		// Path Parameter
		 name := c.Param("name")

		// Query Parameter ( strings )
		loud := c.DefaultQuery("loud", "false")

		greeting := "hello, " + name
		if loud == "true" {	
			greeting = strings.ToUpper(greeting)
		}
		c.JSON(200, gin.H{
			"greeting": greeting,
		})
	 })
// POST endpoint to create a new bookmark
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