package history

import (
	"os"
	"strconv"
	"testing"
	"time"

	"go.etcd.io/bbolt"
)

func TestBboltRepository_SaveAndList(t *testing.T) {
	path := "test.db"
	defer os.Remove(path)

	repo, err := NewBboltRepository(path)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.(*bboltRepository).Close()

	// Save 10 messages
	for i := 0; i < 10; i++ {
		err := repo.Save("message " + strconv.Itoa(i))
		if err != nil {
			t.Fatalf("failed to save message: %v", err)
		}
	}

	// List 5 messages
	history, err := repo.List(5)
	if err != nil {
		t.Fatalf("failed to list messages: %v", err)
	}

	if len(history) != 5 {
		t.Fatalf("expected 5 messages, got %d", len(history))
	}

	if history[0] != "message 5" {
		t.Errorf("expected first message to be 'message 5', got '%s'", history[0])
	}
	if history[4] != "message 9" {
		t.Errorf("expected last message to be 'message 9', got '%s'", history[4])
	}
}

func BenchmarkBboltRepository_Save10k(b *testing.B) {
	path := "bench.db"
	defer os.Remove(path)

	repo, err := NewBboltRepository(path)
	if err != nil {
		b.Fatalf("failed to create repository: %v", err)
	}
	defer repo.(*bboltRepository).Close()

	b.ResetTimer()

	err = repo.(*bboltRepository).db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket(chatBucket)
		for i := 0; i < 10000; i++ {
			key := []byte(time.Now().UTC().Format(time.RFC3339Nano) + strconv.Itoa(i))
			err := bucket.Put(key, []byte("message "+strconv.Itoa(i)))
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		b.Fatalf("failed to save messages in batch: %v", err)
	}

	b.StopTimer()

	if b.Elapsed() > time.Second {
		b.Errorf("saving 10k messages took too long: %v", b.Elapsed())
	}
}
