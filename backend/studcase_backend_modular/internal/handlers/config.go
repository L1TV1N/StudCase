package handlers

import "os"

type Config struct {
    Port string
    JWTSecret string
    DBPath string
    UploadsDir string
    WebhookSecret string
}

func LoadConfigFromEnv() Config {
    c := Config{
        Port: getenv("PORT","3000"),
        JWTSecret: getenv("APP_JWT_SECRET","verysecret"),
        DBPath: getenv("DB_PATH","data/studcase.db"),
        UploadsDir: getenv("UPLOADS_DIR","data/uploads"),
        WebhookSecret: getenv("WEBHOOK_SECRET","webhook_secret"),
    }
    return c
}

func getenv(k, d string) string {
    v := os.Getenv(k)
    if v == "" { return d }
    return v
}
