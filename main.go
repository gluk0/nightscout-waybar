package main

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	NightscoutURL string
	APISecret     string
	Units         string
	LowThreshold  int
	HighThreshold int
}

type GlucoseEntry struct {
	SGV        int    `json:"sgv"`       // Sensor Glucose Value
	Date       int64  `json:"date"`      // Unix timestamp in milliseconds
	Direction  string `json:"direction"` // Trend direction
	Type       string `json:"type"`      // Entry type (sgv)
	DateString string `json:"dateString"`
}

type SwaybarOutput struct {
	Text       string `json:"text"`
	Tooltip    string `json:"tooltip,omitempty"`
	Class      string `json:"class,omitempty"`
	Percentage int    `json:"percentage,omitempty"`
}

func loadConfig() Config {
	config := Config{
		NightscoutURL: os.Getenv("NIGHTSCOUT_URL"),
		APISecret:     os.Getenv("NIGHTSCOUT_API_SECRET"),
		Units:         getEnvWithDefault("NIGHTSCOUT_UNITS", "mg/dL"),
		LowThreshold:  getEnvInt("NIGHTSCOUT_LOW_THRESHOLD", 70),
		HighThreshold: getEnvInt("NIGHTSCOUT_HIGH_THRESHOLD", 180),
	}

	if config.NightscoutURL == "" {
		fmt.Fprintln(os.Stderr, "Error: NIGHTSCOUT_URL environment variable not set")
		os.Exit(1)
	}

	return config
}

func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var intValue int
		if _, err := fmt.Sscanf(value, "%d", &intValue); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func fetchCurrentGlucose(config Config) (*GlucoseEntry, error) {
	url := fmt.Sprintf("%s/api/v1/entries.json?count=1", config.NightscoutURL)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if config.APISecret != "" {
		// Hash the API secret with SHA1 as required by Nightscout
		hash := sha1.Sum([]byte(config.APISecret))
		hashedSecret := hex.EncodeToString(hash[:])
		req.Header.Set("API-SECRET", hashedSecret)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var entries []GlucoseEntry
	if err := json.Unmarshal(body, &entries); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	if len(entries) == 0 {
		return nil, fmt.Errorf("no glucose entries found")
	}

	return &entries[0], nil
}

func getTrendArrow(direction string) string {
	arrows := map[string]string{
		"DoubleUp":          "⇈",
		"SingleUp":          "↑",
		"FortyFiveUp":       "↗",
		"Flat":              "→",
		"FortyFiveDown":     "↘",
		"SingleDown":        "↓",
		"DoubleDown":        "⇊",
		"NOT COMPUTABLE":    "?",
		"RATE OUT OF RANGE": "⚠",
	}

	if arrow, ok := arrows[direction]; ok {
		return arrow
	}
	return "→"
}

func getAlertClass(sgv int, config Config) string {
	if sgv < config.LowThreshold {
		return "critical"
	} else if sgv > config.HighThreshold {
		return "warning"
	}
	return "normal"
}

func convertGlucose(sgv int, units string) string {
	if units == "mmol" || units == "mmol/L" {
		// Convert mg/dL to mmol/L by dividing by 18
		mmol := float64(sgv) / 18.0
		return fmt.Sprintf("%.1f", mmol)
	}
	return fmt.Sprintf("%d", sgv)
}

func formatPlainText(entry *GlucoseEntry, config Config) string {
	arrow := getTrendArrow(entry.Direction)
	glucoseValue := convertGlucose(entry.SGV, config.Units)
	return fmt.Sprintf("%s %s %s", glucoseValue, config.Units, arrow)
}

func formatJSON(entry *GlucoseEntry, config Config) string {
	arrow := getTrendArrow(entry.Direction)
	class := getAlertClass(entry.SGV, config)

	now := time.Now().Unix() * 1000
	minutesAgo := (now - entry.Date) / 1000 / 60

	glucoseValue := convertGlucose(entry.SGV, config.Units)

	output := SwaybarOutput{
		Text: fmt.Sprintf("%s %s %s", glucoseValue, config.Units, arrow),
		Tooltip: fmt.Sprintf("Blood Sugar: %s %s\nTrend: %s\nUpdated: %d min ago",
			glucoseValue, config.Units, entry.Direction, minutesAgo),
		Class: class,
	}

	jsonData, _ := json.Marshal(output)
	return string(jsonData)
}

func main() {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found or error loading it")
	}

	jsonOutput := flag.Bool("json", false, "Output in JSON format for swaybar")
	flag.Parse()

	config := loadConfig()

	entry, err := fetchCurrentGlucose(config)
	if err != nil {
		if *jsonOutput {
			errorOutput := SwaybarOutput{
				Text:    "BG: Error",
				Tooltip: err.Error(),
				Class:   "error",
			}
			jsonData, _ := json.Marshal(errorOutput)
			fmt.Println(string(jsonData))
		} else {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		os.Exit(1)
	}

	if *jsonOutput {
		fmt.Println(formatJSON(entry, config))
	} else {
		fmt.Println(formatPlainText(entry, config))
	}
}
