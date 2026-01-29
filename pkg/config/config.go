package config

import (
	"os"
	"strconv"
	"strings"
)

// load from env, simple
type Config struct {
	GatewayPort     int
	OrdersPort      int
	OrdersGRPCPort  int
	ProductsPort    int
	ProductsGRPCPort int
	NotificationsPort int
	SearchPort      int

	PostgresDSN   string
	RedisAddr     string
	MongoURI      string
	KafkaBrokers  []string
	RabbitMQURL   string
	ElasticURL    string
	OrdersAddr    string
	ProductsAddr  string
}

func Load() *Config {
	return &Config{
		GatewayPort:       getInt("GATEWAY_PORT", 8080),
		OrdersPort:        getInt("ORDERS_PORT", 8081),
		OrdersGRPCPort:    getInt("ORDERS_GRPC_PORT", 50051),
		ProductsPort:      getInt("PRODUCTS_PORT", 8082),
		ProductsGRPCPort:  getInt("PRODUCTS_GRPC_PORT", 50052),
		NotificationsPort: getInt("NOTIFICATIONS_PORT", 8083),
		SearchPort:        getInt("SEARCH_PORT", 8084),

		PostgresDSN:   getEnv("POSTGRES_DSN", "host=localhost user=postgres password=postgres dbname=shopflow port=5432 sslmode=disable"),
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		MongoURI:      getEnv("MONGO_URI", "mongodb://localhost:27017"),
		KafkaBrokers:  getSlice("KAFKA_BROKERS", "localhost:9092"),
		RabbitMQURL:   getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		ElasticURL:    getEnv("ELASTICSEARCH_URL", "http://localhost:9200"),
		OrdersAddr:    getEnv("ORDERS_ADDR", "localhost:8081"),
		ProductsAddr:  getEnv("PRODUCTS_ADDR", "localhost:8082"),
	}
}

func getEnv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func getInt(k string, d int) int {
	if v := os.Getenv(k); v != "" {
		i, _ := strconv.Atoi(v)
		return i
	}
	return d
}

func getSlice(k, d string) []string {
	if v := os.Getenv(k); v != "" {
		return strings.Split(v, ",")
	}
	return []string{d}
}
