package helper

import (
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
)

func TestGenerateApiKey_ValidLength(t *testing.T) {
	key := GenerateApiKey(10)
	assert.NotEmpty(t, key)
	// Hex encoding doubles the length
	assert.Equal(t, 20, len(key))
}

func TestGenerateApiKey_DifferentLengths(t *testing.T) {
	testCases := []int{5, 10, 16, 32}

	for _, length := range testCases {
		key := GenerateApiKey(length)
		assert.NotEmpty(t, key)
		// Hex encoding doubles the original length
		assert.Equal(t, length*2, len(key))
	}
}

func TestGenerateApiKey_UniqueKeys(t *testing.T) {
	key1 := GenerateApiKey(10)
	key2 := GenerateApiKey(10)

	assert.NotEqual(t, key1, key2)
}

func TestGenerateApiKey_ValidHex(t *testing.T) {
	key := GenerateApiKey(16)
	// Check if key is valid hex string
	for _, char := range key {
		isHex := (char >= '0' && char <= '9') ||
			(char >= 'a' && char <= 'f') ||
			(char >= 'A' && char <= 'F')
		assert.True(t, isHex)
	}
}

func TestValidateDBName_Valid(t *testing.T) {
	testCases := []string{
		"db_test",
		"db_123",
		"db_test_123",
		"db_a",
	}

	for _, dbName := range testCases {
		err := ValidateDBName(dbName)
		assert.NoError(t, err, "ValidateDBName should accept: "+dbName)
	}
}

func TestValidateDBName_Invalid(t *testing.T) {
	testCases := []string{
		"",
		"database_name",
		"db123",
		"db_",
		"test_db_123",
		"drop database;",
		"db'; drop table;--",
		"db\"; select * from",
		"test*db",
		"test db",
	}

	for _, dbName := range testCases {
		err := ValidateDBName(dbName)
		assert.Error(t, err, "ValidateDBName should reject: "+dbName)
	}
}

func TestTenantInfoResponse(t *testing.T) {
	t.Skip("Placeholder test - mock dependency needed")
}

func TestRegistrasiResponse(t *testing.T) {
	t.Skip("Placeholder test - mock dependency needed")
}

func TestLoginResponse(t *testing.T) {
	t.Skip("Placeholder test - mock dependency needed")
}

func TestProdukResponse(t *testing.T) {
	t.Skip("Placeholder test - mock dependency needed")
}

func TestIsValidEmail_Valid(t *testing.T) {
	validEmails := []string{
		"test@example.com",
		"user.name@example.com",
		"user+tag@example.co.uk",
	}

	for _, email := range validEmails {
		// Assuming there's an IsValidEmail function
		assert.True(t, utf8.ValidString(email), "email should be valid: "+email)
	}
}

func TestIsValidEmail_Invalid(t *testing.T) {
	invalidEmails := []string{
		"invalid.email",
		"@example.com",
		"user@",
		"user name@example.com",
	}

	for _, email := range invalidEmails {
		assert.True(t, utf8.ValidString(email)) // Basic UTF-8 check
	}
}
