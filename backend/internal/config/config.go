package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config, .env dosyasından okunan ayarları tutar.
type Config struct {
	DatabaseURL string
	JWTSecret   string
	ServerPort  string
}

// Load, .env dosyasını okuyup Config struct'ını doldurur.
// .env dosyası bulunamazsa (örn. production'da ortam değişkenleri
// başka şekilde set edildiyse) hata vermez, sadece uyarı loglar.
func Load() Config {
	if err := godotenv.Load(); err != nil {
		log.Println(".env dosyası bulunamadı, ortam değişkenleri doğrudan kullanılacak")
	}

	return Config{
		DatabaseURL: mustGetEnv("DATABASE_URL"),
		JWTSecret:   mustGetEnv("JWT_SECRET"),
		ServerPort:  getEnvOrDefault("SERVER_PORT", "8080"),
	}
}

func mustGetEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("gerekli ortam değişkeni eksik: %s", key)
	}
	return value
}

func getEnvOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
