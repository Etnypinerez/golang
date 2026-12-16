// Package config carga la configuración desde variables de entorno o archivo .env.
package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                     string
	SecretKey                string
	AccessTokenExpireMinutes int
	DatabasePath             string
	CatAPIBaseURL            string
	CatAPIKey                string
	CatAPITimeout            time.Duration
	CatFactsBaseURL          string
	CORSOrigins              []string
	FrontendDir              string
}

func Load() Config {
	// Carga .env si existe (en producción/Render las variables vienen del entorno)
	_ = godotenv.Load()

	expireMinutes, err := strconv.Atoi(getEnv("ACCESS_TOKEN_EXPIRE_MINUTES", "60"))
	if err != nil || expireMinutes <= 0 {
		expireMinutes = 60
	}

	timeoutSec, err := strconv.Atoi(getEnv("CAT_API_TIMEOUT_SECONDS", "10"))
	if err != nil || timeoutSec <= 0 {
		timeoutSec = 10
	}

	rawOrigins := getEnv("CORS_ORIGINS", "http://localhost:8000,http://127.0.0.1:8000,http://localhost:5500,http://127.0.0.1:5500")
	var origins []string
	for _, o := range strings.Split(rawOrigins, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			origins = append(origins, o)
		}
	}

	return Config{
		Port:                     getEnv("PORT", "8000"),
		SecretKey:                getEnv("SECRET_KEY", "dev-secret-key-cambiar-en-produccion-0123456789abcdef"),
		AccessTokenExpireMinutes: expireMinutes,
		DatabasePath:             getEnv("DATABASE_PATH", "./app.db"),
		CatAPIBaseURL:            strings.TrimRight(getEnv("CAT_API_BASE_URL", "https://api.thecatapi.com/v1"), "/"),
		CatAPIKey:                strings.TrimSpace(os.Getenv("CAT_API_KEY")),
		CatAPITimeout:            time.Duration(timeoutSec) * time.Second,
		CatFactsBaseURL:          strings.TrimRight(getEnv("CAT_FACTS_BASE_URL", "https://catfact.ninja"), "/"),
		CORSOrigins:              origins,
		FrontendDir:              findFrontendDir(),
	}
}

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

// findFrontendDir localiza la carpeta ../frontend o ./frontend según desde dónde se ejecute.
func findFrontendDir() string {
	candidates := []string{
		os.Getenv("FRONTEND_DIR"),
		filepath.Join("..", "frontend"),
		"frontend",
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if info, err := os.Stat(c); err == nil && info.IsDir() {
			return c
		}
	}
	return ""
}
