package boards

// Board represents a record in the Boards DynamoDB table and the Boards API.
type Board struct {
	BoardID   string `dynamodbav:"board_id" json:"board_id"`
	BoardName string `dynamodbav:"board_name" json:"board_name"`
}
