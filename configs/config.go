package configs

import (
	"log"
	"os"

	"github.com/Grafiters/archive/configs/redises"
	"gorm.io/gorm"
)

var (
	DataBase       *gorm.DB
	Redis          *redises.RedisClient
	JwtConfig      *JwtService
	SecretKey      string
	Logger         *LoggerFormat
	Origin         map[string]bool
	Minio          *MinioConfig
	ImageAllowList []string = []string{"png", "jpg", "jpeg"}
	MaxSizeMB      float64  = 10
)

type Config struct {
	RabbitURL      string `yaml:"rabbitmq_url"`
	PostgresURL    string `yaml:"postgres_url"`
	DefaultWorkers int    `yaml:"default_workers"`
}

func Initialize() error {
	Logger = NewLogger()

	db, err := NewDatabase()
	if err != nil {
		log.Fatal(err)
		return err
	}

	DataBase = db

	Redis, err = redises.NewRedisClient(os.Getenv("REDIS_URL"))
	if err != nil {
		return err
	}

	jwt, err := NewJwtConfig()
	if err != nil {
		log.Fatal(err)
		return err
	}
	JwtConfig = jwt

	SecretKey = "skilltest"

	Origin = LoadAllowedOrigins()

	minio, err := NewMinioConfig()
	if err != nil {
		log.Fatal(err)
		return err
	}
	Minio = minio

	return nil
}

func Load() *Config {
	file, err := os.ReadFile("config.yml")
	if err != nil {
		log.Fatalf("failed to read config.yml: %v", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(file, &cfg); err != nil {
		log.Fatalf("failed to parse config.yml: %v", err)
	}
	
	return &cfg
}