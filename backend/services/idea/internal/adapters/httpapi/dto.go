package httpapi

type CreateIdeaRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type UpdateIdeaRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type ChangeIdeaStatusRequest struct {
	Status string `json:"status"`
}

type VoteRequest struct {
	Score int `json:"score"`
}

type AuthorResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type IdeaResponse struct {
	ID          int64           `json:"id"`
	Title       string          `json:"title"`
	Description string          `json:"description,omitempty"`
	AuthorID    int64           `json:"author_id"`
	Author      *AuthorResponse `json:"author,omitempty"`
	Status      string          `json:"status"`
	AvgScore    float64         `json:"avg_score,omitempty"`
	VotesCount  int             `json:"votes_count,omitempty"`
}

type VoteResponse struct {
	IdeaID     int64   `json:"idea_id"`
	AvgScore   float64 `json:"avg_score"`
	VotesCount int     `json:"votes_count"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
