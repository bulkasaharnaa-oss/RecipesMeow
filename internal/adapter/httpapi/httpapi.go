package httpapi

import (
	"cookie/internal/domain"
	"cookie/internal/port"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Handler struct { //храним ссылку на интерфейс, который описывает бизнес логику для работы с рецептами
	recipes port.RecipeUseCase //обработчик хочет обращаться к сервису, а мы ему и разрешим
}

func NewHandler(recipes port.RecipeUseCase) *Handler { //новый обработчик, но новомодный http, ему даем сервис
	return &Handler{recipes: recipes}
}

func (h *Handler) Routes() http.Handler { //дорожка не белая,регистрируем отель для API , говорим куда идти
	mux := http.NewServeMux() //создаем новый мультиплексор, который будет обрабатывать HTTP-запросы
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /recipes", h.createRecipe)
	mux.HandleFunc("GET /recipes", h.listRecipes)
	mux.HandleFunc("GET /recipes/{id}", h.getRecipe)
	mux.HandleFunc("PUT /recipes/{id}", h.updateRecipe)
	mux.HandleFunc("DELETE /recipes/{id}", h.deleteRecipe)
	return mux
}

type recipeDTO struct { //дто это для передачи данных между клиентом и сервером
	ID          int    `json:"id,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Estimation  int    `json:"estimation"`
	SourceURL   string `json:"source_url"`
	UserID      int    `json:"user_id"`
	CategoryID  int    `json:"category_id"`
}

func (dto recipeDTO) toDomain() domain.Recipe { //преобразуем дто в домен, чтобы передать в сервис
	return domain.Recipe{
		ID: dto.ID, Name: dto.Name, Description: dto.Description,
		Estimation: dto.Estimation, SourceURL: dto.SourceURL,
		UserID: dto.UserID, CategoryID: dto.CategoryID,
	}
}

func dtoFromDomain(r domain.Recipe) recipeDTO { //преобразуем домен в дто, чтобы вернуть клиенту, туда сюда обратно, мне не приятно
	return recipeDTO{
		ID: r.ID, Name: r.Name, Description: r.Description,
		Estimation: r.Estimation, SourceURL: r.SourceURL,
		UserID: r.UserID, CategoryID: r.CategoryID,
	}
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) { // проверяем здоровье сервера
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) createRecipe(w http.ResponseWriter, r *http.Request) { //созданем рецепт
	var dto recipeDTO //создаем переменную дто, чтобы получить данные от клиента
	if err := decodeRecipe(r, &dto); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	newID, err := h.recipes.Create(r.Context(), dto.toDomain()) //в сервис кидаем и проверяем
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int{"id": newID}) //вернем клиенту новый ID, чтобы он знал, что рецепт создан
}

func (h *Handler) getRecipe(w http.ResponseWriter, r *http.Request) { //получаем рецепт по ID
	id, err := parseID(r) //парсим ID из URL, если не получилось, то возвращаем ошибку
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	recipe, err := h.recipes.GetByID(r.Context(), id) //находим рецепт по ID
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dtoFromDomain(recipe)) //возвращаем клиенту рецепт в формате JSON
}

func (h *Handler) listRecipes(w http.ResponseWriter, r *http.Request) { //список рецептов, если категория не указана, вернет все
	var categoryID int                                      //по умолчанию 0, что значит все категории
	if raw := r.URL.Query().Get("category_id"); raw != "" { //если дали категорию, то парсим её
		var err error
		if categoryID, err = strconv.Atoi(raw); err != nil {
			writeError(w, http.StatusBadRequest, "invalid category_id")
			return
		}
	}

	recipes, err := h.recipes.List(r.Context(), categoryID) //получаем список по категории
	if err != nil {
		writeDomainError(w, err)
		return
	}

	response := make([]recipeDTO, len(recipes)) //чет мутное, но создаем слайс дто, чтобы вернуть клиенту список рецептов
	for i, recipe := range recipes {            //перебираем список рецептов и преобразуем их в дто
		response[i] = dtoFromDomain(recipe)
	}
	writeJSON(w, http.StatusOK, response) //а дальше кайфуем, возвращаем клиенту список рецептов в формате JSON снова
}

func (h *Handler) updateRecipe(w http.ResponseWriter, r *http.Request) { // редакт рецепта
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var dto recipeDTO //создаем переменную дто, чтобы получить данные от клиента
	if err := decodeRecipe(r, &dto); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	recipe := dto.toDomain() //преобразуем дто в домен, чтобы передать в сервис
	recipe.ID = id           //устанавливаем ID, который получили из URL, чтобы обновить нужный рецепт

	if err := h.recipes.Update(r.Context(), recipe); err != nil { //передаем в сервис, если ошибка, то возвращаем клиенту ошибку
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent) // всё ок, возвращаем 204 No Content, что значит рецепт обновлен
}

func (h *Handler) deleteRecipe(w http.ResponseWriter, r *http.Request) { //удаляем рецепт по ID
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.recipes.Delete(r.Context(), id); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent) //та же самая фигня
}

func parseID(r *http.Request) (int, error) { //парсим ID из URL
	return strconv.Atoi(r.PathValue("id"))
}

func decodeJSON(r *http.Request, v any) error { //декодируем JSON из тела запроса в переменную v, которая может быть любой структурой
	decoder := json.NewDecoder(r.Body) //создаем новый декодер JSON, который будет читать из тела запроса
	decoder.DisallowUnknownFields()    //запрещаем неизвестные поля, чтобы клиент не чувствовал свободы
	return decoder.Decode(v)
}

func writeJSON(w http.ResponseWriter, status int, data any) { //кодируем данные в JSON и пишем их в ответ и кидаем
	w.Header().Set("Content-Type", "application/json; charset=utf-8") //устанавливаем заголовок Content-Type, чтобы клиент понимал, что это JSON
	w.WriteHeader(status)                                             //ставим статус ответа
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) { //записываем ошибку в ответ
	writeJSON(w, status, map[string]string{"error": message}) // и в json
}

func writeDomainError(w http.ResponseWriter, err error) { //формируем из ошибки сервиса http-ответ
	switch {
	case errors.Is(err, domain.ErrInvalidInput): //если ошибка сервиса говорит, что данные невалидные, то возвращаем 400 Bad Request
		writeError(w, http.StatusBadRequest, "invalid input")
	case errors.Is(err, domain.ErrNotFound): //если ошибка сервиса говорит, что рецепт не найден, то возвращаем 404 Not Found
		writeError(w, http.StatusNotFound, "not found")
	default:
		log.Printf("internal error: %v", err) //если ошибка сервиса говорит, что что-то пошло не так, то возвращаем 500 Internal Server Error
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}
func decodeRecipe(r *http.Request, dto *recipeDTO) error {
	contentType := r.Header.Get("Content-Type")

	// Если пришли обычные поля формы
	if strings.HasPrefix(contentType, "application/x-www-form-urlencoded") {
		if err := r.ParseForm(); err != nil {
			return err
		}

		dto.Name = r.FormValue("name")
		dto.Description = r.FormValue("description")
		dto.SourceURL = r.FormValue("source_url")

		var err error

		dto.Estimation, err = strconv.Atoi(r.FormValue("estimation"))
		if err != nil {
			return err
		}

		dto.UserID, err = strconv.Atoi(r.FormValue("user_id"))
		if err != nil {
			return err
		}

		dto.CategoryID, err = strconv.Atoi(r.FormValue("category_id"))
		if err != nil {
			return err
		}

		return nil
	}

	// Иначе принимаем JSON, как раньше
	return decodeJSON(r, dto)
}
