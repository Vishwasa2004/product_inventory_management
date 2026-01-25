package main

import (
	"database/sql"
	"log"
	"time"

	"inventory-app/handlers"
	"inventory-app/repositories"
	"inventory-app/routes"
	"inventory-app/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	connStr := "postgresql://neondb_owner:npg_UnjHlx3hk5ui@ep-small-night-a1zat08j-pooler.ap-southeast-1.aws.neon.tech/inven?sslmode=require&channel_binding=require"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Test database connection
	if err := db.Ping(); err != nil {
		log.Fatal("Cannot connect to database:", err)
	}

	// Initialize repositories
	userRepo := repositories.NewUserRepo(db)
	productRepo := repositories.NewProductRepo(db)
	categoryRepo := repositories.NewCategoryRepo(db)

	// Initialize services
	userService := services.NewUserService(userRepo)
	productService := services.NewProductService(productRepo, categoryRepo)
	categoryService := services.NewCategoryService(categoryRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(userService)
	productHandler := handlers.NewProductHandler(productService)
	categoryHandler := handlers.NewCategoryHandler(categoryService)

	// Setup Gin
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	r.SetTrustedProxies(nil)

	// Setup CORS middleware
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"https://product-inventory-bvec.vercel.app", "https://product-inventory-five.vercel.app"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	r.OPTIONS("/*path", func(c *gin.Context) {
		c.Status(204)
	})

	// Setup routes
	routes.SetupRoutes(r, authHandler, productHandler, categoryHandler)

	log.Println("Server running on :8080")
	log.Println("Use POST /api/auth/signup to create a new user")
	log.Println("Use POST /api/auth/login to get authentication token")
	r.Run(":8080")
}
