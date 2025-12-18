package models

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Store provides typed access to MongoDB collections and common operations.
type Store struct {
	db *mongo.Database
}

// NewStore creates a new Store backed by the provided database handle.
func NewStore(db *mongo.Database) *Store {
	return &Store{db: db}
}

// Collection returns a collection with the given name using server defaults.
func (s *Store) Collection(name string) *mongo.Collection {
	return s.db.Collection(name)
}

// Database returns the underlying database handle.
func (s *Store) Database() *mongo.Database {
	return s.db
}

// Ping verifies the store can reach MongoDB within the timeout.
func (s *Store) Ping(ctx context.Context) error {
	if s == nil || s.db == nil {
		return errors.New("store not initialized")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return s.db.Client().Ping(ctx, nil)
}

// WithTransaction runs the provided function inside a MongoDB session/transaction.
func (s *Store) WithTransaction(ctx context.Context, fn func(sessCtx context.Context) error) error {
	if s == nil {
		return errors.New("store is nil")
	}
	client := s.db.Client()
	sess, err := client.StartSession()
	if err != nil {
		return err
	}
	defer sess.EndSession(ctx)

	txnOpts := options.Transaction()
	_, err = sess.WithTransaction(ctx, func(sc mongo.SessionContext) (interface{}, error) {
		if err := fn(sc); err != nil {
			return nil, err
		}
		return nil, nil
	}, txnOpts)
	return err
}

// randomID generates a cryptographically random 32-hex-character string.
// Falls back to a timestamp-based string if the RNG fails.
func randomID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err == nil {
		return hex.EncodeToString(b)
	}
	return strconv.FormatInt(time.Now().UnixNano(), 10)
}

// RandomID is the exported wrapper for external packages (like agent, call, etc.).
func RandomID() string {
	return randomID()
}

// randomAlphaNum returns a random URL-safe alphanumeric string of length n.
// Uses crypto/rand and avoids external dependencies.
func randomAlphaNum(n int) string {
	const letters = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	if n <= 0 {
		return ""
	}
	out := make([]byte, n)
	// Each byte selects from letters uniformly
	for i := 0; i < n; i++ {
		var b [1]byte
		if _, err := rand.Read(b[:]); err != nil {
			// Fallback to timestamp characters if RNG fails
			ts := strconv.FormatInt(time.Now().UnixNano(), 36)
			out[i] = ts[i%len(ts)]
			continue
		}
		out[i] = letters[int(b[0])%len(letters)]
	}
	return string(out)
}


// Agent collection accessor
func (s *Store) Agents() *mongo.Collection { return s.Collection("agents") }

// PhoneNumbers collection accessor
func (s *Store) PhoneNumbers() *mongo.Collection { return s.Collection("phone_numbers") }

// Calls collection accessor
func (s *Store) Calls() *mongo.Collection { return s.Collection("calls") }

// Transcripts collection accessor
func (s *Store) Transcripts() *mongo.Collection { return s.Collection("transcripts") }

// TranscriptItems collection accessor
func (s *Store) TranscriptItems() *mongo.Collection { return s.Collection("transcript_items") }

func (s *Store) FAQs() *mongo.Collection {
	return s.Collection("faqs")
}