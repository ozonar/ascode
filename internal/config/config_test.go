package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetEnvOrDefault(t *testing.T) {
	// Устанавливаем переменную для теста
	t.Setenv("TEST_VAR", "test_value")

	result := getEnvOrDefault("TEST_VAR", "default")
	assert.Equal(t, "test_value", result)

	result = getEnvOrDefault("NONEXISTENT_VAR", "default")
	assert.Equal(t, "default", result)
}

func TestGetEnvAsInt(t *testing.T) {
	t.Setenv("TEST_INT", "42")

	result := getEnvAsInt("TEST_INT", 10)
	assert.Equal(t, 42, result)

	result = getEnvAsInt("NONEXISTENT_INT", 10)
	assert.Equal(t, 10, result)

	t.Setenv("INVALID_INT", "not_a_number")
	result = getEnvAsInt("INVALID_INT", 10)
	assert.Equal(t, 10, result)
}
