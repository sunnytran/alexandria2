package boards

import "context"

// BoardRepository retrieves boards without exposing the persistence
// implementation to callers.
type BoardRepository interface {
	// ListBoards returns all boards. It returns an empty slice and a nil error
	// when no boards exist, and it must not return partial results with an
	// error. The context controls cancellation and deadlines for retrieval.
	ListBoards(ctx context.Context) ([]Board, error)
}
