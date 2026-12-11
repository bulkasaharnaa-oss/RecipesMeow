package domain

type Recipe struct {
	ID          int
	Name        string
	Description string
	Estimation  int
	SourceURL   string
	UserID      int
	CategoryID  int
}

// описание
