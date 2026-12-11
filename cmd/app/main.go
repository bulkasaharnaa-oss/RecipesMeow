package main

import (
	"cookie/internal/adapter/httpapi"
	"cookie/internal/adapter/mysql"
	"cookie/internal/service"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

//импорты для работы с базой данных, HTTP-сервером, логированием, JSON и временем. Также импортируется драйвер MySQL.

type Category struct { //объявление, но не на авито
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Recipe struct { //характеристики рецепта
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"` //описание
	Estimation  float64 `json:"estimation"`  //оценка рецепта
	SourceURL   string  `json:"source_url"`
	UserID      int     `json:"user_id"`
	CategoryID  *int    `json:"category_id"`
}

type Step struct {
	ID          int    `json:"id"`
	RecipeID    int    `json:"recipe_id"`
	StepNumber  int    `json:"step_number"`
	Description string `json:"description"`
}

type Action struct {
	ID         int       `json:"id"`
	RecipeID   int       `json:"recipe_id"`
	ActionType int       `json:"action_type"`
	CreatedAt  time.Time `json:"created_at"`
}

var db *sql.DB //переменная для хранения соединения с базой данных

func main() {
	dsn := os.Getenv("DB_DSN") //получение строки подключения к базе данных из переменной окружения DB_DSN
	if dsn == "" {
		log.Fatal("DB_DSN is not set")
	}

	var err error
	db, err = sql.Open("mysql", dsn) //открытие соединения с базой данных с использованием строки подключения dsn
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil { //проверка соединения с базой данных
		log.Fatalf("connect to db: %v", err)
	}

	recipeRepo := mysql.NewRecipeRepos(db)
	recipeService := service.NewRecipeService(recipeRepo)
	handler := httpapi.NewHandler(recipeService) //обработчик

	muxHandler := handler.Routes()
	mux, ok := muxHandler.(*http.ServeMux)
	if !ok {
		log.Fatal("routes returned unsupported handler type")
	}

	mux.HandleFunc("/categories", categoriesHandler) //добавление обработчиков для различных маршрутов
	mux.HandleFunc("/actions", actionHandler)
	mux.HandleFunc("/actions/recipe/", deleteFavHandler)
	mux.HandleFunc("/steps", stepsHandler)

	staticFS := os.DirFS("web") //подключение из директории web
	mux.Handle("/", http.FileServer(http.FS(staticFS)))
	log.Println("Starting server on :8080") // подключение к серверу на порту 8080
	log.Fatal(http.ListenAndServe(":8080", mux))
}

////////////////////////////////////////////////////
////////////////////////////////////////////////////
////////////////////////////////////////////////////
////////////////////////////////////////////////////

// GET /categories -> [{"id":1,"name":"Desserts"}] ЭТО СОЗДАНО ПО ОШИБКЕ, НЕ ЧИТАЙ, НЕ ТРОГАЙ, ЭТО НЕ НА АВИТО
func categoriesHandler(w http.ResponseWriter, r *http.Request) { //это было для эксперимента с html, а его мы сдаем позже, тут лютый вайбкод
	if r.Method != http.MethodGet { // мне уже страшно, что я это пишу, но ладно
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rows, err := db.Query("SELECT id, name FROM category")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var list []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		list = append(list, c)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if list == nil {
		list = []Category{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

// GET /steps?recipe_id=N -> [{"id":1,"recipe_id":1,"step_number":1,"description":"..."}]
func stepsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		recipeID := r.URL.Query().Get("recipe_id")
		rows, err := db.Query(
			"SELECT id, recipe_id, step_number, description FROM steps WHERE recipe_id=? ORDER BY step_number",
			recipeID,
		)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()
		var list []Step
		for rows.Next() {
			var s Step
			if err := rows.Scan(&s.ID, &s.RecipeID, &s.StepNumber, &s.Description); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			list = append(list, s)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if list == nil {
			list = []Step{}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)

	case http.MethodPost:
		var s Step

		contentType := r.Header.Get("Content-Type")

		if strings.HasPrefix(contentType, "application/x-www-form-urlencoded") {
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			var err error
			s.RecipeID, err = strconv.Atoi(r.FormValue("recipe_id"))
			if err != nil {
				http.Error(w, "invalid recipe_id", 400)
				return
			}
			s.StepNumber, err = strconv.Atoi(r.FormValue("step_number"))
			if err != nil {
				http.Error(w, "invalid step_number", 400)
				return
			}
			s.Description = r.FormValue("description")
		} else {
			if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
		}
		res, err := db.Exec(
			`INSERT INTO steps (recipe_id, step_number, description) VALUES (?, ?, ?)`,
			s.RecipeID, s.StepNumber, s.Description,
		)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		id, _ := res.LastInsertId()
		s.ID = int(id)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(s)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// GET /actions -> список действий; POST /actions -> добавить действие
func actionHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query("SELECT id, recipe_id, action_type, created_at FROM action")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()
		var list []Action
		for rows.Next() {
			var a Action
			if err := rows.Scan(&a.ID, &a.RecipeID, &a.ActionType, &a.CreatedAt); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			list = append(list, a)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if list == nil {
			list = []Action{}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)

	case http.MethodPost:
		var a Action

		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}

		recipeID, err := strconv.Atoi(r.FormValue("recipe_id"))
		if err != nil {
			http.Error(w, "invalid recipe_id", 400)
			return
		}

		actionType, err := strconv.Atoi(r.FormValue("action_type"))
		if err != nil {
			http.Error(w, "invalid action_type", 400)
			return
		}

		a.RecipeID = recipeID
		a.ActionType = actionType

		res, err := db.Exec(
			"INSERT INTO action (recipe_id, action_type, created_at) VALUES (?, ?, NOW())",
			a.RecipeID, a.ActionType,
		)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		id, _ := res.LastInsertId()
		a.ID = int(id)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(a)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// DELETE /actions/recipe/{id}
func deleteFavHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Вырезаем ID из пути "/actions/recipe/42" -> "42"
	id := strings.TrimPrefix(r.URL.Path, "/actions/recipe/")
	_, err := db.Exec("DELETE FROM action WHERE recipe_id=? AND action_type=3", id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
