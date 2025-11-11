package history

// Repository is the interface for storing and retrieving chat history.
type Repository interface {
	// Save saves a line of chat history.
	Save(chatLine string) error
	// List retrieves the last `limit` lines of chat history.
	List(limit int) ([]string, error)
}
