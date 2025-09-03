package holidays

import "holidays/models"

// For testing
func SetMockHolidays(mockData []models.Holiday) {
	holidays = mockData
}
