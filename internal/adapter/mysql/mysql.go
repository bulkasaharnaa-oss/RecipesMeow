package mysql

import ( //без импорта жить нельзя, поэтому импортируем(((
	"context"
	"database/sql"
	"errors"

	"cookie/internal/domain"
)

type RecipeRepo struct { //создаем репозиторий
	db *sql.DB //в другом файле, создали же db, вот его и используем, чтобы работать с базой данных
}

func NewRecipeRepos(db *sql.DB) *RecipeRepo { //конструктор репозитория, принимает базу данных и возвращает готовый репозиторий
	return &RecipeRepo{db: db}
}

func (r *RecipeRepo) Create(ctx context.Context, recipe domain.Recipe) (int, error) { //вот тут уже страшно, суть функции в добавлении нового
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO recipe (name, description, estimation, source_url, user_id, category_id)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		// ну тут понятно, что добавляем в таблицу recipe
		recipe.Name, recipe.Description, recipe.Estimation, // а дальше исляем поля, которые будем заполнять
		recipe.SourceURL, recipe.UserID, recipe.CategoryID)
	if err != nil {
		return 0, err
	}
	newID, err := result.LastInsertId() //получаем ID нового рецепта, который был добавлен в базу данных
	if err != nil {                     //ну если ошибка, то возвращаем 0 и ошибкууу
		return 0, err
	}
	return int(newID), nil //круто классно вернем ID нового рецепта и nil
}

func (r *RecipeRepo) GetByID(ctx context.Context, id int) (domain.Recipe, error) { //дайте мне рецепт по ID, я его найду в базе данных и верну, честно
	var recipe domain.Recipe
	err := r.db.QueryRowContext(ctx, //выполняем SQL-запрос к базе данных, чтобы получить рецепт по ID  //выбираем все поля из таблицы recipe
		`SELECT id, name, description, estimation, source_url, user_id, category_id         
		 FROM recipe WHERE id = ?`, id). //Where id = ? -  это условие, что ищем рецепт по ID
		Scan(&recipe.ID, &recipe.Name, &recipe.Description, &recipe.Estimation, //заполняем поля структуры recipe значениями из базы данных
			&recipe.SourceURL, &recipe.UserID, &recipe.CategoryID) //сканируем результат в структуру recipe, а дальше кайфуем
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Recipe{}, domain.ErrNotFound // если рецепт не найден, возвращаем ошибку domain.ErrNotFound хз что еще сказать
	}
	return recipe, err //возвращаем найденный рецепт и ошибку (если есть, иначе nil, мы не тревоимся, нам всё скажут)
}

// List теперь будет возвращать список рецептов по категории, если категория не указана, вернет все рецепты, всё или ничего охаё
// у меня память 2 секунды, так что подписываю всё, не бейте

func (r *RecipeRepo) List(ctx context.Context, categoryID int) ([]domain.Recipe, error) {
	rows, err := r.db.QueryContext(ctx, //тут ниже снова страшно, снова SQL-запрос, но уже для списка рецептов, по категории или всё пихаем
		`SELECT id, name, description, estimation, source_url, user_id, category_id
		 FROM recipe
		 WHERE ? = 0 OR category_id = ?`, categoryID, categoryID)
	if err != nil { //опять ошибки да ну емае
		return nil, err
	}
	defer rows.Close()

	recipes := []domain.Recipe{}
	for rows.Next() { //перебираем и кайфуем, пока есть строки в результате запроса
		var recipe domain.Recipe //создаем переменную для хранения рецепта
		err := rows.Scan(&recipe.ID, &recipe.Name, &recipe.Description, &recipe.Estimation,
			&recipe.SourceURL, &recipe.UserID, &recipe.CategoryID)
		if err != nil {
			return nil, err
		}
		recipes = append(recipes, recipe) //добавляем рецепт в список рецептов, который вернем в конце
	}
	return recipes, rows.Err() //вернем список рецептов
}

func (r *RecipeRepo) Update(ctx context.Context, recipe domain.Recipe) error { //обновляем юлин ваще капец
	result, err := r.db.ExecContext(ctx, //э снова запрос к базе данных, чтобы обновить рецепт по ID, если он не шизит
		`UPDATE recipe
		 SET name = ?, description = ?, estimation = ?, source_url = ?, category_id = ?
		 WHERE id = ?`,
		// тут мы обновляем поля рецепта, которые передали в функцию, по ID, который тоже передали, всё передаем оно нам надо
		recipe.Name, recipe.Description, recipe.Estimation, //поля
		recipe.SourceURL, recipe.CategoryID, recipe.ID) //ID
	if err != nil {
		return err
	}
	return ensureRowAffected(result) //если обнова в теме, все ок, если нет, то вернем ошибку
}

func (r *RecipeRepo) Delete(ctx context.Context, id int) error { //удаляем мусор ввиде рецепта
	result, err := r.db.ExecContext(ctx, `DELETE FROM recipe WHERE id = ?`, id) //да всё как обычно
	if err != nil {
		return err
	}
	return ensureRowAffected(result) //либо найс, либо пипец
}

func ensureRowAffected(result sql.Result) error { //проверяем норм ли удаление или обновление прошло, если нет, анлак гг бб
	affected, err := result.RowsAffected() //дайте мне количество поюзанных
	if err != nil {                        //бан
		return err
	}
	if affected == 0 { //нет, значит рецепт не найден, бан
		return domain.ErrNotFound
	}
	return nil //жить можно, всё ок
}
