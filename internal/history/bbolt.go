package history

import (
	"sync"
	"time"

	"go.etcd.io/bbolt"
)

var (
	chatBucket = []byte("chat")
)

// bboltRepository is a bbolt implementation of the history Repository.
type bboltRepository struct {
	db *bbolt.DB
	mu sync.RWMutex
}

// NewBboltRepository creates a new bboltRepository.
func NewBboltRepository(path string) (Repository, error) {
	db, err := bbolt.Open(path, 0600, &bbolt.Options{Timeout: 1 * time.Second})
	if err != nil {
		return nil, err
	}

	err = db.Update(func(tx *bbolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists(chatBucket)
		return err
	})
	if err != nil {
		return nil, err
	}

	return &bboltRepository{db: db}, nil
}

// Save saves a line of chat history to the bbolt database.
func (r *bboltRepository) Save(chatLine string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(chatBucket)
		// Use a timestamp as the key to keep items in order
		key := []byte(time.Now().UTC().Format(time.RFC3339Nano))
		return b.Put(key, []byte(chatLine))
	})
}

// List retrieves the last `limit` lines of chat history from the bbolt database.
func (r *bboltRepository) List(limit int) ([]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var history []string
	err := r.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(chatBucket)
		c := b.Cursor()

		// Seek to the last key and iterate backwards
		for k, v := c.Last(); k != nil && len(history) < limit; k, v = c.Prev() {
			history = append(history, string(v))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Reverse the history to get it in the correct order
	for i, j := 0, len(history)-1; i < j; i, j = i+1, j-1 {
		history[i], history[j] = history[j], history[i]
	}

	return history, nil
}

// Close closes the bbolt database.
func (r *bboltRepository) Close() error {
	return r.db.Close()
}
