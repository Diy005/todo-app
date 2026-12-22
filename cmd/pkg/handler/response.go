package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type errorResponse struct {
	Message string `json:"message"`//Структура для ответа с ошибкой.Эта структура говорит: «Ответ будет в виде JSON объекта, где ключ — message, а значение — текст ошибки».
}

type statusResponse struct {
	Status string `json:"status"`//труктура для успешного ответа. Она используется, когда операция прошла успешно, но возвращать какие-то данные не нужно
}

func newErrorResponse(c *gin.Context, statusCode int, message string){
	logrus.Error(message)//Записывает текст ошибки в лог (в вашем терминале).
	c.AbortWithStatusJSON(statusCode, errorResponse{message})
}
//AbortWithStatusJSON — очень важный метод. Он не только отправляет JSON (второй аргумент) и устанавливает HTTP-статус (первый аргумент), но и прерывает выполнение цепочки обработчиков. Это значит, что если мы вызвали ошибку в createList, Gin не пойдет дальше выполнять другие middleware. 
// Он просто отдаст ошибку клиенту и остановится. Внутри мы передаем errorResponse{message}, который превратится в {"message": "ваш текст"}.


//Эта функция — "спасательный круг".
//Вместо того чтобы в каждом обработчике писать c.JSON(500, ...), вы вызываете newErrorResponse. Это экономит код, гарантирует единый формат ошибок 