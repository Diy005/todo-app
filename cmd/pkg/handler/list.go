package handler

import (
	"net/http"
	"strconv"

	"github.com/Diy005/todo-app"
	"github.com/gin-gonic/gin"
)

func (h *Handler) createList(c *gin.Context){
	userId, err := getUserId(c)
	if err != nil {
		return
	}//Достаем userId из контекста (который туда положил middleware). Если ошибка — getUserId уже отправил ответ клиенту, и мы просто выходим.

	var input todo.TodoList
	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, err.Error())
		return 
	}

	id, err := h.services.TodoList.Create(userId, input)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}//Передаем userId и input в сервис для создания списка.

	c.JSON(http.StatusOK, map[string]interface{}{
		"id": id,
	})
}

type getAllListsResponse struct {
	Data []todo.TodoList `json:"data"`
}

func (h *Handler) getALLLists(c *gin.Context){
	userId, err := getUserId(c)
	if err != nil {
		return
	}

	lists, err := h.services.TodoList.GetAll(userId)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}// Берем ID пользователя и просим сервис вернуть все списки этого пользователя.

	c.JSON(http.StatusOK, getAllListsResponse{
		Data: lists,
	})//Отправляем массив списков. getAllListsResponse — это структура, которая оборачивает массив в объект {"data": [...]}. Зачем? Для удобства фронтенда
}

func (h *Handler) getListById(c *gin.Context){
	userId, err := getUserId(c)
	if err != nil {
		return
	}
	
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid id param")
		return//Достаем userId (из токена). c.Param("id") — берет id из URL (например, из /api/lists/1 он достанет "1"). strconv.Atoi — конвертирует строку "1" в число 1.
	} 

	list, err := h.services.TodoList.GetById(userId, id)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, list)
//Идем в сервис за списком. Отдаем его клиенту как JSON.
}
//(Остальные функции updateList, deleteList и все в item.go работают по такому же принципу: доставить ID из URL/контекста, вызвать сервис, отдать ответ или ошибку).
func (h *Handler) updateList(c *gin.Context){
	userId, err := getUserId(c)
	if err != nil {
		return
	}
	
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid id param")
		return
	} 

		var input todo.UpdateListInput
		if err := c.BindJSON(&input); err != nil {
			newErrorResponse(c, http.StatusBadRequest, err.Error())
			return
		}
		if err := h.services.TodoList.Update(userId, id, input); err != nil{
			newErrorResponse(c, http.StatusInternalServerError, err.Error())
			return
		}

		c.JSON(http.StatusOK, statusResponse{"ok"})
	}

func (h *Handler) deleteList(c *gin.Context){
userId, err := getUserId(c)
	if err != nil {
		return
	}
	
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid id param")
		return
	} 

	err = h.services.TodoList.Delete(userId, id)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, statusResponse{
		Status: "ok",
	})

}