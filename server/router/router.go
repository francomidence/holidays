package router

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"holidays/server/controllers"
	"holidays/server/middlewares"
	"holidays/services/holidays"
	"net/http"
	"time"
)

func InitRouter() *gin.Engine {
	router := gin.New()

	// Initialize rate limiter
	rateLimiter := middlewares.NewRateLimiter(1, time.Second*1, 1)

	//Apply middleware for CORS, request ID generation, and rate limiting
	router.Use(
		middlewares.RequestIDMiddleware(),
		middlewares.RequestIDMiddleware(),
		middlewares.RateLimiterMiddleware(rateLimiter))

	holidaysService := holidays.NewHolidaysService()
	holidaysController := controllers.NewHolidaysController(holidaysService)

	api := router.Group("api")
	{
		v1 := api.Group("v1")
		{
			holidaysRouter := v1.Group("/holidays")
			{
				holidaysRouter.GET("/", holidaysController.GetHolidays)
			}
		}
	}

	router.GET("/health", func(c *gin.Context) {
		logrus.Info("Health check probe received")
		c.Status(http.StatusOK)
	})

	return router

}
