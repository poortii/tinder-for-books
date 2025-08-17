package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

var db *sql.DB

// We'll create a simple struct to hold the rating data from the frontend
type RatingRequest struct {
	BookID      int `json:"book_id"`
	RatingValue int `json:"rating_value"`
}

func main() {
	// Connect to the database
	connStr := "user=postgres password=Tomandjerry123@sql dbname=book_app sslmode=disable"
	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Test the connection
	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Successfully connected to the database!")

	router := gin.Default()

	// Configure CORS middleware
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://127.0.0.1:5500"},
		AllowMethods:     []string{"GET", "POST"},
		AllowHeaders:     []string{"Content-Type"},
		AllowCredentials: true,
	}))

	// API endpoint to get a book that has not been rated by user_id = 1
	router.GET("/api/books", func(c *gin.Context) {
		var book Book
		// Use a more complex query to exclude books already rated by user_id = 1
		err := db.QueryRow(`
        SELECT b.book_id, b.title, b.author, b.genre
        FROM books b
        LEFT JOIN user_ratings ur ON b.book_id = ur.book_id AND ur.user_id = 1
        WHERE ur.rating_id IS NULL
        ORDER BY RANDOM()
        LIMIT 1
    `).Scan(&book.ID, &book.Title, &book.Author, &book.Genre)

		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusOK, gin.H{"error": "No new books to show!"})
				return
			}
			log.Printf("Error fetching book: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get a book"})
			return
		}
		c.JSON(http.StatusOK, book)
	})

	// New API endpoint to handle the rating
	router.POST("/api/rate", func(c *gin.Context) {
		var req RatingRequest
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Insert the rating into the database. We use a dummy user_id=1 for now.
		_, err := db.Exec("INSERT INTO user_ratings (user_id, book_id, rating_value) VALUES ($1, $2, $3)", 1, req.BookID, req.RatingValue)
		if err != nil {
			log.Printf("Error inserting rating: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save rating"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Rating saved successfully"})
	})

	// Run the server
	router.Run(":8080")
}

type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Genre  string `json:"genre"`
}
