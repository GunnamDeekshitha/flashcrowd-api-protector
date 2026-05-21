package config

import (
	"os"
	"strconv"
)

// Config holds the dynamic settings for the API protector.
type Config struct {
	Port              string
	NormalRate        float64
	SpikeRate         float64
	SpikeThreshold    float64
	RecoveryThreshold float64
}

// LoadConfig parses environment variables and returns a configuration.
func LoadConfig() *Config {
	return &Config{
		Port:              getEnv("PORT", "8080"),
		NormalRate:        getEnvFloat("NORMAL_RATE", 50.0),
		SpikeRate:         getEnvFloat("SPIKE_RATE", 5.0),
		SpikeThreshold:    getEnvFloat("SPIKE_THRESHOLD", 100.0),
		RecoveryThreshold: getEnvFloat("RECOVERY_THRESHOLD", 50.0),
	}
}

func getEnv(key, defaultVal string) string {
	if val, exists := os.LookupEnv(key); exists {
		return val
	}
	return defaultVal
}

func getEnvFloat(key string, defaultVal float64) float64 {
	if val, exists := os.LookupEnv(key); exists {
		if parsed, err := strconv.ParseFloat(val, 64); err == nil {
			return parsed
		}
	}
	return defaultVal
}
