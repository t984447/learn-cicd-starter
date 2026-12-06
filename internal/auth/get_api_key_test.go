package get_api_key_test

import (
    "auth"
	"net/http"
	"testing"
)

func TestGetAPIKey(t *testing.T) {
	// Define the test cases.
	tests := []struct {
		name        string
		authHeader  string
		wantAPIKey  string
		wantError   error
	}{
		{
			name:       "valid API key",
			authHeader: "ApiKey my-secret-key",
			wantAPIKey: "my-secret-key",
			wantError:  nil,
		},
		{
			name:       "missing authorization header",
			authHeader: "",
			wantAPIKey: "",
			wantError:  ErrNoAuthHeaderIncluded,
		},
		{
			name:       "invalid authorization scheme",
			authHeader: "Bearer my-secret-key",
			wantAPIKey: "",
			wantError:  errors.New("malformed authorization header"),
		},
		{
			name:       "malformed authorization header",
			authHeader: "ApiKey",
			wantAPIKey: "",
			wantError:  errors.New("malformed authorization header"),
		},
	}

	// Run each test case.
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create HTTP headers and set Authorization if provided.
			headers := http.Header{}
			if tt.authHeader != "" {
				headers.Set("Authorization", tt.authHeader)
			}

			// Call the function being tested.
			gotAPIKey, gotErr := GetAPIKey(headers)

			// Check the returned API key.
			if gotAPIKey != tt.wantAPIKey {
				t.Errorf("GetAPIKey() API key = %q, want %q",
					gotAPIKey, tt.wantAPIKey)
			}

			// Check whether the expected error was returned.
			if tt.wantError == nil {
				if gotErr != nil {
					t.Errorf("GetAPIKey() error = %v, want nil", gotErr)
				}
			} else if gotErr == nil || gotErr.Error() != tt.wantError.Error() {
				t.Errorf("GetAPIKey() error = %v, want %v",
					gotErr, tt.wantError)
			}
		})
	}
}