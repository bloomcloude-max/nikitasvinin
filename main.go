package main

import (
	"net/http"
	"os"
	"time"

	"moder/database"
	"moder/handlers"
	"moder/models"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func seedGifts(db *gorm.DB) {
	var count int64
	db.Model(&models.Gift{}).Count(&count)
	if count > 0 {
		return
	}
	gifts := []models.Gift{
		{Name: "Расслабляющий массаж", Description: "Классический массаж всего тела для полного расслабления", Category: "массажи", Price: 7500, PremiumLevel: "Basic", Rating: 4.7, ImageURL: "/static/massage1.jpg"},
		{Name: "Premium SPA день", Description: "Целый день в лучшем SPA города", Category: "spa", Price: 35000, PremiumLevel: "Premium", Rating: 4.9, ImageURL: "/static/spa1.jpg"},
		{Name: "VIP Чекап", Description: "Полное обследование организма в VIP-клинике", Category: "чекапы", Price: 120000, PremiumLevel: "VIP", Rating: 5.0, ImageURL: "/static/checkup1.jpg"},
		{Name: "Йога-ретрит на Бали", Description: "7 дней йоги и медитаций на берегу океана", Category: "ретриты", Price: 85000, PremiumLevel: "VIP", Rating: 4.8, ImageURL: "/static/retreat1.jpg"},
		{Name: "Групповая медитация", Description: "Месячный абонемент на групповые медитации", Category: "медитации", Price: 4500, PremiumLevel: "Basic", Rating: 4.5, ImageURL: "/static/meditation1.jpg"},
		{Name: "Персональная йога", Description: "10 индивидуальных занятий йогой с тренером", Category: "йога-программы", Price: 28000, PremiumLevel: "Premium", Rating: 4.6, ImageURL: "/static/yoga1.jpg"},
		{Name: "Тайский массаж", Description: "Аутентичный тайский массаж 90 минут", Category: "массажи", Price: 12000, PremiumLevel: "Premium", Rating: 4.8, ImageURL: "/static/massage2.jpg"},
		{Name: "SPA для двоих", Description: "Романтический SPA-день для пары", Category: "spa", Price: 55000, PremiumLevel: "VIP", Rating: 4.9, ImageURL: "/static/spa2.jpg"},
		{Name: "Базовый чекап", Description: "Стандартное обследование здоровья", Category: "чекапы", Price: 8000, PremiumLevel: "Basic", Rating: 4.4, ImageURL: "/static/checkup2.jpg"},
		{Name: "Ретрит осознанности", Description: "Уикенд практик осознанности в загородном отеле", Category: "ретриты", Price: 22000, PremiumLevel: "Premium", Rating: 4.7, ImageURL: "/static/retreat2.jpg"},
		{Name: "Випрассана курс", Description: "10-дневный курс медитации Випрассана", Category: "медитации", Price: 15000, PremiumLevel: "Premium", Rating: 4.9, ImageURL: "/static/meditation2.jpg"},
		{Name: "Йога в горах", Description: "Интенсивная йога-программа в горах", Category: "йога-программы", Price: 45000, PremiumLevel: "VIP", Rating: 4.8, ImageURL: "/static/yoga2.jpg"},
	}
	for _, g := range gifts {
		db.Create(&g)
	}
}

func main() {
	db := database.InitDB()
	db.AutoMigrate(&models.Gift{}, &models.CartItem{}, &models.Order{}, &models.OrderItem{})
	seedGifts(db)

	r := gin.Default()

	// CORS: разрешаем фронтенд
	frontOrigin := os.Getenv("FRONT_ORIGIN")
	if frontOrigin == "" {
		frontOrigin = "http://localhost:3000"
	}
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{frontOrigin, "http://localhost:8080"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Статика и шаблоны
	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")

	cartHandler := handlers.NewCartHandler()
	orderHandler := handlers.NewOrderHandler()
	giftHandler := handlers.NewGiftHandler()

	// API
	api := r.Group("/api")
	{
		// Gifts
		api.GET("/gifts", giftHandler.GetGifts)
		api.GET("/gifts/:id", giftHandler.GetGift)

		// Cart
		api.POST("/cart/add", cartHandler.AddItem)
		api.GET("/cart", cartHandler.GetCart)
		api.PUT("/cart/:item_id", cartHandler.UpdateItem)
		api.DELETE("/cart/:item_id", cartHandler.RemoveItem)
		api.POST("/cart/clear", cartHandler.ClearCart)

		// Order
		api.POST("/order", orderHandler.CreateOrder)
		api.GET("/orders", orderHandler.GetOrders)
	}

	// Главная страница
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	r.Run(":8080")
}
