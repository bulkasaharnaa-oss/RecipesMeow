package service

import (
	"context" //импортируем пакет context для управления контекстом выполнения
	"cookie/internal/domain"
	"cookie/internal/port"
	"strings"
)

type RecipeService struct { //создаем структуру, внутри неё хранится интерфейс репозитория рецептов
	recipe port.RecipeRepos //внутри неё хранится интерфейс репозитория рецептов, который будет использоваться для взаимодействия с базой данных
}

func NewRecipeService(recipes port.RecipeRepos) *RecipeService { //взял репоз и вернкл готовый сервис для работы с рецептами
	return &RecipeService{recipe: recipes}
}
func (s *RecipeService) Create(ctx context.Context, recipe domain.Recipe) (int, error) { //получил данные, проверил, передал в репозиторий, вернул результат
	if err := validateRecipe(recipe); err != nil { //если данные не прошли проверку, возвращаем ошибку, логично
		return 0, err
	}
	return s.recipe.Create(ctx, recipe)
}
func (s *RecipeService) List(ctx context.Context, categoryID int) ([]domain.Recipe, error) { //то же самое, только для списка рецептов
	return s.recipe.List(ctx, categoryID) //вернет рецепты по категории, если категория не указана, вернет все рецепты
}
func (s *RecipeService) GetByID(ctx context.Context, id int) (domain.Recipe, error) { //получаем рецепт по ID
	return s.recipe.GetByID(ctx, id)
}
func (s *RecipeService) Update(ctx context.Context, recipe domain.Recipe) error { //обновляем рецепт, проверяем данные, если все ок, передаем в репозиторий
	if err := validateRecipe(recipe); err != nil { //если данные не прошли проверку, возвращаем ошибку все очень логично ауф
		return err
	}
	return s.recipe.Update(ctx, recipe)
}
func (s *RecipeService) Delete(ctx context.Context, id int) error { //удаляем тупой рецепт по ID, дальше как обычно
	return s.recipe.Delete(ctx, id)
}

// вроде важная функция, думайте
func validateRecipe(recipe domain.Recipe) error { //проверяем данные рецепта
	if strings.TrimSpace(recipe.Name) == "" { //название не должно быть пустым, крч strings.TrimSpace удаляет пробелы по краям
		return domain.ErrInvalidInput
	}
	if recipe.Estimation < 0 { //оценка не должна быть отрицательной, блин правда что ли
		return domain.ErrInvalidInput
	}
	if recipe.UserID <= 0 || recipe.CategoryID <= 0 { //если отрицательные ID, то ошибка, логично
		return domain.ErrInvalidInput
	}
	return nil //если всё четко, то возвращаем nil, что значит ошибок нет
}
