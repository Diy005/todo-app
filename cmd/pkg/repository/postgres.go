package repository

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

const(//Константы с названиями таблиц.
	usersTable = "users"
	todoListsTable = "todo_lists"
	usersListsTable = "users_lists"
	todoItemsTable = "todo_items"
	listsItemsTable = "lists_items"
)

type Config struct{// Структура для хранения настроек подключения.
	Host string        
	Port string
	Username string
	Password string
	DBName string
	SSLMode string
}

func NewPostgresDB(cfg Config) (*sqlx.DB, error){//Она принимает настройки (cfg) и возвращает:*sqlx.DB — объект подключения к базe или  ошибку
	db,err := sqlx.Open("postgres", fmt.Sprintf("host=%s port=%s user=%s dbname=%s password=%s sslmode=%s",
	cfg.Host, cfg.Port, cfg.Username, cfg.DBName, cfg.Password, cfg.SSLMode))//  Сборка строки подключения и открытие базы.
	if err != nil {
		return nil,err
	}

	err = db.Ping()// Проверка реального подключения.Метод Ping отправляет "пинг" (проверочный сигнал) в базу данных.
	if err != nil {
		return nil, err
	}
	return db, nil
}