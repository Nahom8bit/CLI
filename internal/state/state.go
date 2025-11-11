package state

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"go.etcd.io/bbolt"
)

var (
	sessionsBucket = []byte("sessions")
)

// Session represents a user session.
type Session struct {
	UUID      uuid.UUID
	Start     time.Time
	LastModel string
	FilePath  string
}

// Repository is the interface for storing and retrieving session state.
type Repository struct {
	db *bbolt.DB
}

// NewRepository creates a new state Repository.
func NewRepository(path string) (*Repository, error) {
	db, err := bbolt.Open(path, 0600, &bbolt.Options{Timeout: 1 * time.Second})
	if err != nil {
		return nil, err
	}

	err = db.Update(func(tx *bbolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists(sessionsBucket)
		return err
	})
	if err != nil {
		return nil, err
	}

	return &Repository{db: db}, nil
}

// CreateSession creates a new session and saves it to the database.
func (r *Repository) CreateSession(lastModel, filePath string) (*Session, error) {
	session := &Session{
		UUID:      uuid.New(),
		Start:     time.Now().UTC(),
		LastModel: lastModel,
		FilePath:  filePath,
	}

	err := r.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(sessionsBucket)
		data, err := json.Marshal(session)
		if err != nil {
			return err
		}
		return b.Put([]byte(session.UUID.String()), data)
	})
	if err != nil {
		return nil, err
	}
	return session, nil
}

// ReadSession retrieves a session from the database.
func (r *Repository) ReadSession(id uuid.UUID) (*Session, error) {
	var session Session
	err := r.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(sessionsBucket)
		data := b.Get([]byte(id.String()))
		if data == nil {
			return nil // Not found
		}
		return json.Unmarshal(data, &session)
	})
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// UpdateSession updates an existing session in the database.
func (r *Repository) UpdateSession(session *Session) error {
	return r.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(sessionsBucket)
		data, err := json.Marshal(session)
		if err != nil {
			return err
		}
		return b.Put([]byte(session.UUID.String()), data)
	})
}

// DeleteSession deletes a session from the database.
func (r *Repository) DeleteSession(id uuid.UUID) error {
	return r.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(sessionsBucket)
		return b.Delete([]byte(id.String()))
	})
}

// Close closes the bbolt database.
func (r *Repository) Close() error {
	return r.db.Close()
}
