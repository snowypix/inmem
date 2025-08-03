package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type WeatherForecast struct {
	Date         string "json:date"
	TemperatureC int    "json:temperatureC"
	Summary      string "json:summary"
}

type Response struct {
	Count              int               "json:count"
	AverageTemperature float64           "json:averageTemperature"
	Data               []WeatherForecast "json:data"
}

var forecasts []WeatherForecast

const numWorkers = 8 // Or runtime.NumCPU()

func handleWeather(w http.ResponseWriter, r *http.Request) {
	summary := r.URL.Query().Get("summary")
	minTempStr := r.URL.Query().Get("minTemp")
	maxTempStr := r.URL.Query().Get("maxTemp")

	minTemp := -1000
	maxTemp := 1000

	if minTempStr != "" {
		if val, err := strconv.Atoi(minTempStr); err == nil {
			minTemp = val
		}
	}
	if maxTempStr != "" {
		if val, err := strconv.Atoi(maxTempStr); err == nil {
			maxTemp = val
		}
	}

	// Prepare for parallel work
	chunkSize := len(forecasts) / numWorkers
	var wg sync.WaitGroup
	resultCh := make(chan []WeatherForecast, numWorkers)
	sumCh := make(chan int, numWorkers)

	for i := 0; i < numWorkers; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == numWorkers-1 {
			end = len(forecasts)
		}
		wg.Add(1)

		go func(start, end int) {
			defer wg.Done()
			localResult := make([]WeatherForecast, 0, 1000)
			localSum := 0

			for _, f := range forecasts[start:end] {
				if summary != "" && !strings.Contains(strings.ToLower(f.Summary), strings.ToLower(summary)) {
					continue
				}
				if f.TemperatureC < minTemp || f.TemperatureC > maxTemp {
					continue
				}
				localResult = append(localResult, f)
				localSum += f.TemperatureC
			}
			resultCh <- localResult
			sumCh <- localSum
		}(start, end)
	}

	// Wait for all workers
	wg.Wait()
	close(resultCh)
	close(sumCh)

	// Merge results
	finalResults := make([]WeatherForecast, 0, 10000)
	totalSum := 0

	for res := range resultCh {
		finalResults = append(finalResults, res...)
	}
	for s := range sumCh {
		totalSum += s
	}

	avg := 0.0
	if len(finalResults) > 0 {
		avg = float64(totalSum) / float64(len(finalResults))
	}

	resp := Response{
		Count:              len(finalResults),
		AverageTemperature: avg,
		Data:               finalResults,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
func generateWeatherData(n int) []WeatherForecast {
	summaries := []string{"Sunny", "Cloudy", "Rainy", "Hot", "Windy", "Storm", "Snowy"}
	rng := rand.New(rand.NewSource(42))
	forecasts := make([]WeatherForecast, 0, n)

	for i := 0; i < n; i++ {
		date := time.Now().AddDate(0, 0, i).Format("2006-01-02")
		temp := rng.Intn(50) - 10
		summary := summaries[rng.Intn(len(summaries))]
		forecasts = append(forecasts, WeatherForecast{
			Date:         date,
			TemperatureC: temp,
			Summary:      summary,
		})
	}

	return forecasts
}
func main() {
	forecasts = generateWeatherData(100_000)

	http.HandleFunc("/weatherforecast", handleWeather)

	log.Println("Server started on :5000")
	log.Fatal(http.ListenAndServe(":5000", nil))
}
