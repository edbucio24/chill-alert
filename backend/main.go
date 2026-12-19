package main

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

const weatherCacheTTL = 2 * time.Minute

// withStation looks up the :id in the URL and returns a 404 if it doesn't exist.
func withStation(handler func(*gin.Context, *Station)) gin.HandlerFunc {
	return func(c *gin.Context) {
		station := findStation(c.Param("id"))
		if station == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "station not found"})
			return
		}
		handler(c, station)
	}
}

func main() {
	initDB()
	startPoller()

	getForecast := cached(weatherCacheTTL, fetchForecast)
	getHourly := cached(weatherCacheTTL, fetchHourlyForStation)

	router := gin.Default()

	router.GET("/api/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	router.GET("/api/stations", func(c *gin.Context) {
		c.JSON(http.StatusOK, stations)
	})

	router.GET("/api/crops", func(c *gin.Context) {
		c.JSON(http.StatusOK, crops)
	})

	router.GET("/api/stations/:id/weather", withStation(func(c *gin.Context, station *Station) {
		limits, ok := findLimits(c.Query("crop"), c.Query("stage"))
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "unknown crop or stage"})
			return
		}

		forecast, err := getForecast(station)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, buildWeather(station, forecast, limits))
	}))

	router.GET("/api/stations/:id/hourly", withStation(func(c *gin.Context, station *Station) {
		hourly, err := getHourly(station)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, hourly)
	}))

	router.GET("/api/stations/:id/history", withStation(func(c *gin.Context, station *Station) {
		hours, err := strconv.Atoi(c.DefaultQuery("hours", "24"))
		if err != nil || hours < 1 {
			hours = 24
		}

		readings, err := getReadingHistory(station.ID, hours)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, readings)
	}))

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
