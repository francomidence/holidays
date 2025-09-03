package holidays

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"holidays/models"

	"github.com/cenkalti/backoff/v4"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var (
	// Ensures holiday data is initialized only once
	once sync.Once
	// List of holidays
	holidays []models.Holiday
)

const (
	maxRetries = 3

	url = "https://api.victorsanmartin.com/feriados/en.json"
)

type HolidaysService struct {
	// Here we can call another service or a database repository
}

func NewHolidaysService() *HolidaysService {
	return &HolidaysService{}
}

// fetchWithRetry is a decorator/wrapper for HTTP GET with retry, error unwrapping, and logging
func fetchWithRetry(c *gin.Context, url string) (*http.Response, error) {
	requestID := c.GetString("RequestID")
	logrus.Infof("Request ID %s: Attempting to fetch data from %s", requestID, url)

	var resp *http.Response
	var fetchErr error

	// Define the operation to retry
	operation := func() error {
		var err error
		resp, err = http.Get(url)
		if err != nil {
			return err // Return error to trigger retry
		}
		if resp.StatusCode != http.StatusOK {
			return errors.New("unexpected status code: " + resp.Status) // Wrap non-200 errors
		}
		return nil
	}

	// Exponential backoff setup
	backOffSetup := backoff.NewExponentialBackOff()
	// Max total retry time
	backOffSetup.MaxElapsedTime = 30 * time.Second

	// Limit retries
	err := backoff.Retry(operation, backoff.WithMaxRetries(backOffSetup, maxRetries))
	if err != nil {
		// Unwrap and log the error
		var netErr *net.OpError
		if errors.As(err, &netErr) {
			logrus.Errorf("Request ID %s: Network error fetching %s: %v (op: %s)", requestID, url, err, netErr.Op)
		} else if errors.Is(err, backoff.Permanent(err)) {
			logrus.Errorf("Request ID %s: Permanent error fetching %s: %v", requestID, url, err)
		} else {
			logrus.Errorf("Request ID %s: Failed to fetch %s after retries: %v", requestID, url, err)
		}
		fetchErr = err
		return nil, fetchErr
	}

	logrus.Infof("Request ID %s: Successfully fetched data from %s", requestID, url)
	return resp, nil
}

func (s *HolidaysService) InitializeHolidayData(c *gin.Context) error {
	requestID := c.GetString("RequestID")
	logrus.Infof("Request ID %s: Initializing holiday data", requestID)

	var initErr error

	// Ensures data is only fetched once even if there are multiple calls
	once.Do(func() {
		resp, err := fetchWithRetry(c, url)
		if err != nil {
			initErr = err // Set error without panic
			return
		}

		// Defer close with logging instead of overwriting initErr
		defer func() {
			if closeErr := resp.Body.Close(); closeErr != nil {
				logrus.Errorf("Request ID %s: Failed to close response body: %v", requestID, closeErr)
			}
		}()

		var holidaysResponse models.HolidaysResponse
		if err := json.NewDecoder(resp.Body).Decode(&holidaysResponse); err != nil {
			logrus.Errorf("Request ID %s: Failed to decode holiday data: %v", requestID, err)
			initErr = err
			return
		}

		holidays = holidaysResponse.Data
	})

	if initErr != nil {
		logrus.Errorf("Request ID %s: Initialization failed: %v", requestID, initErr)
		return initErr
	}

	logrus.Infof("Request ID %s: Successfully initialized holiday data with %d holidays", requestID, len(holidays))
	return nil
}

func (s *HolidaysService) GetFilteredHolidays(c *gin.Context, filterType string, startDate, endDate time.Time) []models.Holiday {
	requestID := c.GetString("RequestID")

	var filtered []models.Holiday
	for _, holiday := range holidays {
		holidayDate, _ := time.Parse("2006-01-02", holiday.Date)

		if (filterType == "" || strings.EqualFold(holiday.Type, filterType)) &&
			(startDate.IsZero() || !holidayDate.Before(startDate)) &&
			(endDate.IsZero() || !holidayDate.After(endDate)) {
			filtered = append(filtered, holiday)
		}
	}
	logrus.Infof("Request ID %s: Filtering holidays by type '%s' and date range '%v' to '%v', found %d results", requestID, filterType, startDate, endDate, len(filtered))
	return filtered
}

func (s *HolidaysService) GetHolidays(c *gin.Context) []models.Holiday {
	requestID := c.GetString("RequestID")
	logrus.Infof("Request ID %s: Retrieving all holidays", requestID)
	return holidays
}
