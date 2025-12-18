package config

import (
	"os"
	"testing"
)

func TestGetenvDefault(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		envValue string
		default_ string
		want     string
	}{
		{
			name:     "returns env value when set",
			key:      "TEST_KEY",
			envValue: "test-value",
			default_: "default-value",
			want:     "test-value",
		},
		{
			name:     "returns default when env not set",
			key:      "TEST_KEY_NOT_SET",
			envValue: "",
			default_: "default-value",
			want:     "default-value",
		},
		{
			name:     "returns default when env is empty string",
			key:      "TEST_KEY_EMPTY",
			envValue: "",
			default_: "default-value",
			want:     "default-value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			} else {
				os.Unsetenv(tt.key)
			}

			got := GetenvDefault(tt.key, tt.default_)
			if got != tt.want {
				t.Errorf("GetenvDefault(%q, %q) = %q, want %q", tt.key, tt.default_, got, tt.want)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	// Save original values
	origPort := os.Getenv("PORT")
	origPublicBaseURL := os.Getenv("PUBLIC_BASE_URL")
	origTwilioAuthToken := os.Getenv("TWILIO_AUTH_TOKEN")

	defer func() {
		if origPort != "" {
			os.Setenv("PORT", origPort)
		} else {
			os.Unsetenv("PORT")
		}
		if origPublicBaseURL != "" {
			os.Setenv("PUBLIC_BASE_URL", origPublicBaseURL)
		} else {
			os.Unsetenv("PUBLIC_BASE_URL")
		}
		if origTwilioAuthToken != "" {
			os.Setenv("TWILIO_AUTH_TOKEN", origTwilioAuthToken)
		} else {
			os.Unsetenv("TWILIO_AUTH_TOKEN")
		}
	}()

	t.Run("uses defaults when env vars not set", func(t *testing.T) {
		os.Unsetenv("PORT")
		os.Unsetenv("PUBLIC_BASE_URL")
		os.Unsetenv("TWILIO_AUTH_TOKEN")

		cfg := Load()
		if cfg.Port != "8080" {
			t.Errorf("Load().Port = %q, want %q", cfg.Port, "8080")
		}
		if cfg.PublicBaseURL != "" {
			t.Errorf("Load().PublicBaseURL = %q, want %q", cfg.PublicBaseURL, "")
		}
		if cfg.TwilioAuthToken != "" {
			t.Errorf("Load().TwilioAuthToken = %q, want %q", cfg.TwilioAuthToken, "")
		}
	})

	t.Run("uses env vars when set", func(t *testing.T) {
		os.Setenv("PORT", "9090")
		os.Setenv("PUBLIC_BASE_URL", "https://example.com")
		os.Setenv("TWILIO_AUTH_TOKEN", "test-token")

		cfg := Load()
		if cfg.Port != "9090" {
			t.Errorf("Load().Port = %q, want %q", cfg.Port, "9090")
		}
		if cfg.PublicBaseURL != "https://example.com" {
			t.Errorf("Load().PublicBaseURL = %q, want %q", cfg.PublicBaseURL, "https://example.com")
		}
		if cfg.TwilioAuthToken != "test-token" {
			t.Errorf("Load().TwilioAuthToken = %q, want %q", cfg.TwilioAuthToken, "test-token")
		}
	})
}

func TestGetDeepgramAPIKey(t *testing.T) {
	orig := os.Getenv("DEEPGRAM_API_KEY")
	defer func() {
		if orig != "" {
			os.Setenv("DEEPGRAM_API_KEY", orig)
		} else {
			os.Unsetenv("DEEPGRAM_API_KEY")
		}
	}()

	t.Run("returns trimmed value", func(t *testing.T) {
		os.Setenv("DEEPGRAM_API_KEY", "  test-key  ")
		got := GetDeepgramAPIKey()
		if got != "test-key" {
			t.Errorf("GetDeepgramAPIKey() = %q, want %q", got, "test-key")
		}
	})

	t.Run("returns empty when not set", func(t *testing.T) {
		os.Unsetenv("DEEPGRAM_API_KEY")
		got := GetDeepgramAPIKey()
		if got != "" {
			t.Errorf("GetDeepgramAPIKey() = %q, want %q", got, "")
		}
	})
}

func TestGetDeepgramAPIEndpoint(t *testing.T) {
	orig := os.Getenv("DEEPGRAM_API_ENDPOINT")
	defer func() {
		if orig != "" {
			os.Setenv("DEEPGRAM_API_ENDPOINT", orig)
		} else {
			os.Unsetenv("DEEPGRAM_API_ENDPOINT")
		}
	}()

	t.Run("returns custom endpoint when set", func(t *testing.T) {
		os.Setenv("DEEPGRAM_API_ENDPOINT", "https://custom.example.com/v1")
		got := GetDeepgramAPIEndpoint()
		if got != "https://custom.example.com/v1" {
			t.Errorf("GetDeepgramAPIEndpoint() = %q, want %q", got, "https://custom.example.com/v1")
		}
	})

	t.Run("returns default when not set", func(t *testing.T) {
		os.Unsetenv("DEEPGRAM_API_ENDPOINT")
		got := GetDeepgramAPIEndpoint()
		if want := "https://api.deepgram.com/v1"; got != want {
			t.Errorf("GetDeepgramAPIEndpoint() = %q, want %q", got, want)
		}
	})
}

func TestGetTwilioAccountSID(t *testing.T) {
	orig := os.Getenv("TWILIO_ACCOUNT_SID")
	defer func() {
		if orig != "" {
			os.Setenv("TWILIO_ACCOUNT_SID", orig)
		} else {
			os.Unsetenv("TWILIO_ACCOUNT_SID")
		}
	}()

	t.Run("returns value when set", func(t *testing.T) {
		os.Setenv("TWILIO_ACCOUNT_SID", "test-sid")
		got, err := GetTwilioAccountSID()
		if err != nil {
			t.Errorf("GetTwilioAccountSID() error = %v, want nil", err)
		}
		if got != "test-sid" {
			t.Errorf("GetTwilioAccountSID() = %q, want %q", got, "test-sid")
		}
	})

	t.Run("returns error when not set", func(t *testing.T) {
		os.Unsetenv("TWILIO_ACCOUNT_SID")
		_, err := GetTwilioAccountSID()
		if err == nil {
			t.Error("GetTwilioAccountSID() error = nil, want error")
		}
	})
}

func TestGetMongoURI(t *testing.T) {
	origMongoURI := os.Getenv("MONGODB_URI")
	origMongoURI2 := os.Getenv("MONGO_URI")
	origMongoURL := os.Getenv("MONGO_URL")

	defer func() {
		if origMongoURI != "" {
			os.Setenv("MONGODB_URI", origMongoURI)
		} else {
			os.Unsetenv("MONGODB_URI")
		}
		if origMongoURI2 != "" {
			os.Setenv("MONGO_URI", origMongoURI2)
		} else {
			os.Unsetenv("MONGO_URI")
		}
		if origMongoURL != "" {
			os.Setenv("MONGO_URL", origMongoURL)
		} else {
			os.Unsetenv("MONGO_URL")
		}
	}()

	t.Run("returns error when not set", func(t *testing.T) {
		os.Unsetenv("MONGODB_URI")
		os.Unsetenv("MONGO_URI")
		os.Unsetenv("MONGO_URL")
		_, err := GetMongoURI()
		if err == nil {
			t.Error("GetMongoURI() error = nil, want error")
		}
	})

	t.Run("validates mongodb:// prefix", func(t *testing.T) {
		os.Setenv("MONGODB_URI", "mongodb://localhost:27017")
		got, err := GetMongoURI()
		if err != nil {
			t.Errorf("GetMongoURI() error = %v, want nil", err)
		}
		if got != "mongodb://localhost:27017" {
			t.Errorf("GetMongoURI() = %q, want %q", got, "mongodb://localhost:27017")
		}
	})

	t.Run("validates mongodb+srv:// prefix", func(t *testing.T) {
		os.Setenv("MONGODB_URI", "mongodb+srv://user:pass@cluster.mongodb.net/")
		got, err := GetMongoURI()
		if err != nil {
			t.Errorf("GetMongoURI() error = %v, want nil", err)
		}
		if got != "mongodb+srv://user:pass@cluster.mongodb.net/" {
			t.Errorf("GetMongoURI() = %q, want %q", got, "mongodb+srv://user:pass@cluster.mongodb.net/")
		}
	})

	t.Run("returns error for invalid URI", func(t *testing.T) {
		os.Setenv("MONGODB_URI", "invalid://localhost")
		_, err := GetMongoURI()
		if err == nil {
			t.Error("GetMongoURI() error = nil, want error")
		}
	})
}

func TestGetMongoDatabaseName(t *testing.T) {
	orig := os.Getenv("MONGODB_DB")
	defer func() {
		if orig != "" {
			os.Setenv("MONGODB_DB", orig)
		} else {
			os.Unsetenv("MONGODB_DB")
		}
	}()

	t.Run("extracts name from URI path", func(t *testing.T) {
		got := GetMongoDatabaseName("mongodb://localhost:27017/mydb")
		if got != "mydb" {
			t.Errorf("GetMongoDatabaseName() = %q, want %q", got, "mydb")
		}
	})

	t.Run("uses env var when URI has no path", func(t *testing.T) {
		os.Setenv("MONGODB_DB", "envdb")
		got := GetMongoDatabaseName("mongodb://localhost:27017/")
		if got != "envdb" {
			t.Errorf("GetMongoDatabaseName() = %q, want %q", got, "envdb")
		}
	})

	t.Run("defaults to sf1 when neither set", func(t *testing.T) {
		os.Unsetenv("MONGODB_DB")
		got := GetMongoDatabaseName("mongodb://localhost:27017/")
		if got != "sf1" {
			t.Errorf("GetMongoDatabaseName() = %q, want %q", got, "sf1")
		}
	})
}
