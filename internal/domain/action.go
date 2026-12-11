package domain

import "time"

const (
	ActionView     = 1 //просмотр
	ActionCook     = 2 //приготовлен
	ActionFavorite = 3 // кинуть в любимку
)

type Action struct {
	ID         int
	CreatedAt  time.Time
	ActionType int
	RecipeID   int
}

// описание
