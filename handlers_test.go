package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

func TestGetHome(t *testing.T) {
	// Setup
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	// Execute
	err := getHome(c)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var response map[string]string
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Welcome to the Simple Echo Server!", response["message"])
	assert.Equal(t, "1.0.0", response["version"])
}

func TestGetHealth(t *testing.T) {
	// Setup
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	// Execute
	err := getHealth(c)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var response HealthResponse
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "healthy", response.Status)
	assert.Equal(t, "1.0.0", response.Version)
	assert.WithinDuration(t, time.Now(), response.Timestamp, time.Second)
}

func TestGetUserByID(t *testing.T) {
	// Setup
	e := echo.New()

	tests := []struct {
		name           string
		userID         string
		expectedStatus int
		expectedUser   *User
		expectedError  string
	}{
		{
			name:           "Valid user ID",
			userID:         "1",
			expectedStatus: http.StatusOK,
			expectedUser:   &User{ID: 1, Name: "John Doe", Email: "john@example.com"},
		},
		{
			name:           "Non-existent user ID",
			userID:         "999",
			expectedStatus: http.StatusNotFound,
			expectedError:  "User not found",
		},
		{
			name:           "Invalid user ID",
			userID:         "invalid",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid user ID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/users/"+tt.userID, nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)
			c.SetParamNames("id")
			c.SetParamValues(tt.userID)

			// Execute
			err := getUserByID(c)

			// Assert
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, rec.Code)

			if tt.expectedUser != nil {
				var user User
				err = json.Unmarshal(rec.Body.Bytes(), &user)
				assert.NoError(t, err)
				assert.Equal(t, *tt.expectedUser, user)
			} else if tt.expectedError != "" {
				var response map[string]string
				err = json.Unmarshal(rec.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedError, response["error"])
			}
		})
	}
}

func TestCreateUser(t *testing.T) {
	// Setup
	e := echo.New()

	// Reset nextUserID for consistent testing
	originalNextUserID := nextUserID
	defer func() { nextUserID = originalNextUserID }()
	nextUserID = 100

	tests := []struct {
		name           string
		requestBody    string
		expectedStatus int
		expectedError  string
		validateUser   bool
	}{
		{
			name:           "Valid user creation",
			requestBody:    `{"name":"Test User","email":"test@example.com"}`,
			expectedStatus: http.StatusCreated,
			validateUser:   true,
		},
		{
			name:           "Missing name",
			requestBody:    `{"email":"test@example.com"}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Name and email are required",
		},
		{
			name:           "Missing email",
			requestBody:    `{"name":"Test User"}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Name and email are required",
		},
		{
			name:           "Invalid JSON",
			requestBody:    `{"name":"Test User","email":}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid request body",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(tt.requestBody))
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			// Execute
			err := createUser(c)

			// Assert
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, rec.Code)

			if tt.validateUser {
				var user User
				err = json.Unmarshal(rec.Body.Bytes(), &user)
				assert.NoError(t, err)
				assert.Equal(t, 100, user.ID)
				assert.Equal(t, "Test User", user.Name)
				assert.Equal(t, "test@example.com", user.Email)
				nextUserID = 101 // Increment for next test
			} else if tt.expectedError != "" {
				var response map[string]string
				err = json.Unmarshal(rec.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedError, response["error"])
			}
		})
	}
}

func TestCalculate(t *testing.T) {
	// Setup
	e := echo.New()

	tests := []struct {
		name           string
		operation      string
		a              string
		b              string
		expectedStatus int
		expectedResult *float64
		expectedError  string
	}{
		{
			name:           "Addition",
			operation:      "add",
			a:              "5",
			b:              "3",
			expectedStatus: http.StatusOK,
			expectedResult: floatPtr(8),
		},
		{
			name:           "Subtraction",
			operation:      "subtract",
			a:              "10",
			b:              "4",
			expectedStatus: http.StatusOK,
			expectedResult: floatPtr(6),
		},
		{
			name:           "Multiplication",
			operation:      "multiply",
			a:              "6",
			b:              "7",
			expectedStatus: http.StatusOK,
			expectedResult: floatPtr(42),
		},
		{
			name:           "Division",
			operation:      "divide",
			a:              "15",
			b:              "3",
			expectedStatus: http.StatusOK,
			expectedResult: floatPtr(5),
		},
		{
			name:           "Division by zero",
			operation:      "divide",
			a:              "10",
			b:              "0",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Division by zero is not allowed",
		},
		{
			name:           "Invalid operation",
			operation:      "modulo",
			a:              "10",
			b:              "3",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Unsupported operation: modulo. Supported operations: add, subtract, multiply, divide",
		},
		{
			name:           "Invalid parameter a",
			operation:      "add",
			a:              "invalid",
			b:              "3",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid number for parameter 'a'",
		},
		{
			name:           "Invalid parameter b",
			operation:      "add",
			a:              "5",
			b:              "invalid",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid number for parameter 'b'",
		},
		{
			name:           "Decimal numbers",
			operation:      "multiply",
			a:              "2.5",
			b:              "4.2",
			expectedStatus: http.StatusOK,
			expectedResult: floatPtr(10.5),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/calculate/"+tt.operation+"/"+tt.a+"/"+tt.b, nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)
			c.SetParamNames("operation", "a", "b")
			c.SetParamValues(tt.operation, tt.a, tt.b)

			// Execute
			err := calculate(c)

			// Assert
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, rec.Code)

			if tt.expectedResult != nil {
				var response CalculationResponse
				err = json.Unmarshal(rec.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, tt.operation, response.Operation)
				assert.Equal(t, *tt.expectedResult, response.Result)
			} else if tt.expectedError != "" {
				var response map[string]string
				err = json.Unmarshal(rec.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedError, response["error"])
			}
		})
	}
}

// Helper function to create float64 pointer
func floatPtr(f float64) *float64 {
	return &f
}
