package routes

import (
	"log"

	"github.com/ETU-devs/gear-slot-be/internal/auth"
	"github.com/ETU-devs/gear-slot-be/internal/handlers"
	"github.com/ETU-devs/gear-slot-be/internal/middleware"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func New(db *gorm.DB, tokens auth.Tokens) *gin.Engine {
	r := gin.New()
	r.HandleMethodNotAllowed = true
	r.NoRoute(func(c *gin.Context) { c.JSON(404, gin.H{"error": "маршрут не найден"}) })
	r.NoMethod(func(c *gin.Context) { c.JSON(405, gin.H{"error": "метод не поддерживается"}) })
	_ = r.SetTrustedProxies(nil)
	// Не используем gin.Logger/Recovery: URL и дамп запроса могут содержать секреты.
	r.Use(func(c *gin.Context) {
		defer func() {
			if recover() != nil {
				log.Print("panic при обработке HTTP-запроса")
				c.AbortWithStatusJSON(500, gin.H{"error": "внутренняя ошибка"})
			}
		}()
		c.Header("X-Content-Type-Options", "nosniff")
		c.Next()
	})
	h := handlers.Handler{DB: db, Tokens: tokens}
	api := r.Group("/api")
	api.POST("/auth/register", h.Register)
	api.POST("/auth/login", h.Login)
	api.Use(middleware.RequireAuth(db, tokens))
	api.POST("/auth/logout", h.Logout)
	api.GET("/auth/me", h.Me)
	api.GET("/equipment", h.ListEquipment)
	api.GET("/equipment/:id", h.GetEquipment)
	api.GET("/equipment/:id/availability", h.GetEquipmentAvailability)
	api.POST("/equipment", middleware.RequireRole("admin"), h.CreateEquipment)
	api.PATCH("/equipment/:id", middleware.RequireRole("admin"), h.UpdateEquipment)
	api.GET("/favorites", h.ListFavorites)
	api.GET("/favorites/ids", h.ListFavoriteIDs)
	api.PUT("/favorites/:id", h.AddFavorite)
	api.DELETE("/favorites/:id", h.RemoveFavorite)
	api.POST("/bookings", h.CreateBooking)
	api.GET("/bookings", h.ListBookings)
	api.GET("/bookings/:id", h.GetBooking)
	api.PATCH("/bookings/:id", h.UpdateBooking)
	api.DELETE("/bookings/:id", h.DeleteBooking)
	return r
}
