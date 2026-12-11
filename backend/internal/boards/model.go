package boards

// Board is the application/domain representation of a board. Serialization
// concerns belong to the persistence and transport types in their respective
// layers.
type Board struct {
	BoardID   string
	BoardName string
}

// boardItem is the DynamoDB persistence representation of a board.
type boardItem struct {
	BoardID   string `dynamodbav:"board_id"`
	BoardName string `dynamodbav:"board_name"`
}

func boardFromItem(item boardItem) Board {
	return Board{BoardID: item.BoardID, BoardName: item.BoardName}
}
