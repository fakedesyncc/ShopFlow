package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

// just load defaults, wow
func TestLoad(t *testing.T) {
	cfg := Load()
	assert.Equal(t, 8080, cfg.GatewayPort)
	assert.Equal(t, "localhost:6379", cfg.RedisAddr)
	assert.NotEmpty(t, cfg.OrdersAddr)
	assert.NotEmpty(t, cfg.ProductsAddr)
}

func TestLoad_OrdersAddrEnv(t *testing.T) {
	os.Setenv("ORDERS_ADDR", "orders:8081")
	defer os.Unsetenv("ORDERS_ADDR")
	cfg := Load()
	assert.Equal(t, "orders:8081", cfg.OrdersAddr)
}
