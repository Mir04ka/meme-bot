package domain

type Meme struct {
	ID          int
	FileIDs     []string
	IsPhoto     bool
	Prioritized bool
}
