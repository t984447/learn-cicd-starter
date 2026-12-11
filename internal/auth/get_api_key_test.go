package auth

import (
	"net/http"
	"testing"
)

// Define the error that the package uses
//var ErrNoAuthHeaderIncluded = errors.New("no authorization header included")

// TestGetAPIKey tests the GetAPIKey function with various inputs
func TestGetAPIKey(t *testing.T) {
	tests := []struct {
		name        string
		headers     http.Header
		expectedKey string
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid ApiKey header",
			headers: http.Header{
				"Authorization": {"ApiKey secret-key-123"},
			},
			expectedKey: "secret-key-123",
			expectError: false,
		},
		{
			name:        "missing authorization header",
			headers:     http.Header{},
			expectedKey: "",
			expectError: true,
			errorMsg:    ErrNoAuthHeaderIncluded.Error(),
		},
		{
			name: "empty authorization header value",
			headers: http.Header{
				"Authorization": {""},
			},
			expectedKey: "",
			expectError: true,
			errorMsg:    ErrNoAuthHeaderIncluded.Error(),
		},
		{
			name: "wrong prefix - Bearer",
			headers: http.Header{
				"Authorization": {"Bearer token123"},
			},
			expectedKey: "",
			expectError: true,
			errorMsg:    "malformed authorization header",
		},
		{
			name: "wrong prefix - Basic",
			headers: http.Header{
				"Authorization": {"Basic dXNlcjpwYXNz"},
			},
			expectedKey: "",
			expectError: true,
			errorMsg:    "malformed authorization header",
		},
		{
			name: "no space separator",
			headers: http.Header{
				"Authorization": {"ApiKeysecret123"},
			},
			expectedKey: "",
			expectError: true,
			errorMsg:    "malformed authorization header",
		},
		{
			name: "ApiKey with lowercase",
			headers: http.Header{
				"Authorization": {"apikey secret456"},
			},
			expectedKey: "",
			expectError: true,
			errorMsg:    "malformed authorization header",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := GetAPIKey(tt.headers)

			// Check error expectation
			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
					return
				}
				if tt.errorMsg != "" && err.Error() != tt.errorMsg {
					t.Errorf("expected error '%s', got '%s'", tt.errorMsg, err.Error())
				}
				return
			}

			// Check no error case
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if result != tt.expectedKey {
				t.Errorf("expected key '%s', got '%s'", tt.expectedKey, result)
			}
		})
	}
}

