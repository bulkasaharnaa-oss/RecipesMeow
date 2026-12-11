package port

// интерфейсы для работы с рецептами, пользователями, категориями и шагами
//мы здесь закон, сами назначим правила, сами будем решать, что делать с рецептами, пользователями, категориями и шагами
import (
	"context"
	"cookie/internal/domain"
)

type RecipeRepos interface { // что будет делать с рецептами, пользователями, категориями и шагами
	Create(ctx context.Context, recipe domain.Recipe) (int, error)
	GetByID(ctx context.Context, id int) (domain.Recipe, error)
	List(ctx context.Context, categoryID int) ([]domain.Recipe, error)
	Update(ctx context.Context, recipe domain.Recipe) error
	Delete(ctx context.Context, id int) error
}
type RecipeUseCase interface { //описание бизнес логики
	Create(ctx context.Context, recipe domain.Recipe) (int, error)
	GetByID(ctx context.Context, id int) (domain.Recipe, error)
	List(ctx context.Context, categoryID int) ([]domain.Recipe, error)
	Update(ctx context.Context, recipe domain.Recipe) error
	Delete(ctx context.Context, id int) error
}
type UserRepos interface {
	Create(ctx context.Context, recipe domain.User) (int, error)
	GetByID(ctx context.Context, id int) (domain.User, error)
	List(ctx context.Context, categoryID int) ([]domain.User, error)
	Update(ctx context.Context, recipe domain.User) error
	Delete(ctx context.Context, id int) error
	//первое для данных, второе для бизнес логики, третье для действий - всё по делу

}
type CategoryRepos interface {
	Create(ctx context.Context, recipe domain.Category) (int, error)
	GetByID(ctx context.Context, id int) (domain.Category, error)
	List(ctx context.Context, categoryID int) ([]domain.Category, error)
	Update(ctx context.Context, recipe domain.Category) error
	Delete(ctx context.Context, id int) error
}
type StepRepos interface {
	Create(ctx context.Context, recipe domain.Step) (int, error)
	GetByID(ctx context.Context, id int) (domain.Step, error)
	List(ctx context.Context, categoryID int) ([]domain.Step, error)
	Update(ctx context.Context, recipe domain.Step) error
	Delete(ctx context.Context, id int) error
}
type ActionUseCase interface {
	Create(ctx context.Context, recipe domain.Action) (int, error)
	GetByID(ctx context.Context, id int) (domain.Action, error)
	List(ctx context.Context, categoryID int) ([]domain.Action, error)
	Update(ctx context.Context, recipe domain.Action) error
	Delete(ctx context.Context, id int) error
}

//context.Context - это для передачи между функциями, позволяет отменять операции и тд
