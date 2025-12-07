package main

import (
	"log"
	"os"
	"zakatchain/blockchain"
	"zakatchain/middleware"
	"zakatchain/models"
	"zakatchain/routes"
	"zakatchain/zakat"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize database connection (optional for testing)
	dbConnected := false
	if err := models.InitDB(); err != nil {
		log.Printf("⚠️  Database connection failed: %v", err)
		log.Println("⚠️  Running in NO-DATABASE mode (for testing only)")
		log.Println("⚠️  Data will not persist - use mock data")
		
		// Initialize mock storage with default user
		models.GetMockStorage()
		log.Println("✅ Mock storage initialized with default user:")
		log.Println("   📧 Email: asad12@gmail.com")
		log.Println("   🔑 Password: 12345678")
	} else {
		dbConnected = true
		log.Println("✅ Database connected successfully")
		
		// Auto-migrate database models
		if err := models.AutoMigrate(); err != nil {
			log.Printf("Warning: Failed to migrate database: %v", err)
		} else {
			log.Println("✅ Database migrations complete")
		}
	}

	// Initialize blockchain
	bc := blockchain.GetBlockchain()
	
	if dbConnected {
		if err := bc.LoadFromDatabase(); err != nil {
			log.Printf("Warning: Failed to load blockchain from database: %v", err)
			log.Println("Initializing new blockchain with genesis block...")
			if err := bc.InitializeGenesisBlock(); err != nil {
				log.Printf("Warning: Failed to initialize genesis block: %v", err)
			}
		}

		// Validate blockchain integrity on startup
		if !bc.ValidateChain() {
			log.Println("Warning: Blockchain validation failed!")
		} else {
			log.Printf("✅ Blockchain loaded successfully. Height: %d", len(bc.Blocks))
		}

		// Initialize UTXO set from database
		if err := blockchain.LoadUTXOSet(); err != nil {
			log.Printf("Warning: Failed to load UTXO set: %v", err)
		}

		// Start Zakat scheduler (runs daily at 00:00 UTC)
		zakat.StartZakatScheduler()
		log.Println("✅ Zakat scheduler started - will run daily at 00:00 UTC")
	} else {
		log.Println("⚠️  Skipping blockchain initialization (no database)")
		log.Println("⚠️  Skipping Zakat scheduler (no database)")
	}

	// Setup Gin router
	router := gin.Default()

	// CORS configuration
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:5173", "http://localhost:3000", os.Getenv("FRONTEND_URL")}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	config.AllowCredentials = true
	router.Use(cors.New(config))

	// Rate limiting middleware
	router.Use(middleware.RateLimiter())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "healthy",
			"blockchain_height": len(bc.Blocks),
			"utxo_count": len(blockchain.GetUTXOSet()),
		})
	})

	// Setup routes
	routes.SetupAuthRoutes(router)
	routes.SetupWalletRoutes(router)
	routes.SetupTransactionRoutes(router)
	routes.SetupBlockchainRoutes(router)
	routes.SetupReportRoutes(router)
	routes.SetupLogRoutes(router)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 ZakatChain server starting on port %s", port)
	log.Printf("📦 Total blocks: %d", len(bc.Blocks))
	log.Printf("💎 Total UTXOs: %d", len(blockchain.GetUTXOSet()))
	log.Printf("📊 Pending transactions: %d", len(bc.PendingTransactions))

	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
