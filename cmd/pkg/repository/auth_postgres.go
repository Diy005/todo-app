package repository

import (
	"fmt"

	"github.com/Diy005/todo-app"
	"github.com/jmoiron/sqlx"
)

type AuthPostgres struct {
	db *sqlx.DB    //Структура (класс) для работы с базой. Внутри неё лежит db — это подключение к PostgreSQL. Все методы этой структуры будут иметь доступ к базе.
}

func NewAuthPostgres(db *sqlx.DB) *AuthPostgres {
	return &AuthPostgres{db: db} // Конструктор. Он создаёт экземпляр AuthPostgres и передаёт туда подключение к базе. Это вызывается один раз в main.go или repository.go
}

func (r *AuthPostgres) CreateUser(user todo.User) (int, error) { // Метод для создания пользователя\\ возвращает ID созданного пользователя (или ошибку)
	var id int
	query := fmt.Sprintf("INSERT INTO %s (name, username, password_hash) values ($1, $2, $3) RETURNING id", usersTable)
	
	row := r.db.QueryRow(query, user.Name, user.Username, user.Password)
	if err := row.Scan(&id); err != nil{
		return 0, err
	}
	return id, nil
}

func (r *AuthPostgres) GetUser(username, password string) (todo.User, error) {//Метод для входа 
	var user todo.User
	query := fmt.Sprintf("SELECT id FROM %s WHERE username=$1 AND password_hash=$2", usersTable)
	err := r.db.Get(&user, query, username, password)

	return user, err
}