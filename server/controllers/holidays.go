package controllers

import (
	"net/http"
	"time"

	"holidays/services/holidays"

	"github.com/gin-gonic/gin"
)

type HolidaysController interface {
	GetHolidays(c *gin.Context)
}

type holidaysController struct {
	holidaysService *holidays.HolidaysService
}

func NewHolidaysController(holidaysService *holidays.HolidaysService) HolidaysController {
	return &holidaysController{
		holidaysService: holidaysService,
	}
}

func (ctrl *holidaysController) GetHolidays(c *gin.Context) {
	// Initialize the data if not already done
	if len(ctrl.holidaysService.GetHolidays(c)) == 0 {
		if err := ctrl.holidaysService.InitializeHolidayData(c); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to initialize holiday data"})
			return
		}
	}

	filterType := c.Query("type")
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	var startDate, endDate time.Time
	var err error

	if startDateStr != "" {
		startDate, err = time.Parse("2006-01-02", startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start_date format. Use YYYY-MM-DD"})
			return
		}
	}

	if endDateStr != "" {
		endDate, err = time.Parse("2006-01-02", endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end_date format. Use YYYY-MM-DD"})
			return
		}
	}

	holidaysList := ctrl.holidaysService.GetFilteredHolidays(c, filterType, startDate, endDate)

	if c.GetHeader("Accept") == "application/xml" {
		c.XML(http.StatusOK, holidaysList)
	} else {
		c.JSON(http.StatusOK, holidaysList)
	}
}
