package repository

import (
	"github.com/Diy005/todo-app"
	"github.com/jmoiron/sqlx"
)

type Authorization interface {//Любой тип, который хочет называться Authorization, обязан иметь методы CreateUser и GetUser с такими-то аргументами»
	CreateUser(user todo.User) (int, error)
	GetUser(username, password string) (todo.User, error)
}

type TodoList interface {//Интерфейс для работы со списками. 
	Create(userId int, list todo.TodoList) (int, error)//метод принимает userId чтобы пользователь мог работать только со своими списками.
	GetAll(userId int) ([]todo.TodoList, error)
	GetById(userId, listId int) (todo.TodoList, error)
	Delete(userId, listId int) error
	Update(userId, listId int, input todo.UpdateListInput) error
}

type TodoItem interface {//  Интерфейс для работы с элементами (задачами). Логика та же, но для элементов.
	Create( listId int, item todo.TodoItem) (int, error)
	GetAll(userId, listId int) ([]todo.TodoItem, error)
	GetById(userId, itemId int) (todo.TodoItem, error)
	Delete(userId, itemId int) error
	Update(userId, itemId int, input todo.UpdateItemInput) error
}

type Repository struct {
	Authorization
	TodoList
	TodoItem
}//Это значит, что Repository автоматически получает все методы от Authorization, TodoList и TodoItem.
//Зачем это нужно? Чтобы в main.go можно было передать всего одну переменную repos в сервисы. И в сервисах вы сможете писать repos.TodoList.Create(...)

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		Authorization: NewAuthPostgres(db),
		TodoList:      NewTodoListPostgres(db),
		TodoItem:      NewTodoItemPostgres(db),
	}
}