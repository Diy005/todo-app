package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const(
	authorizationHeader = "Authorization"// имя HTTP-заголовка, куда клиент кладет токен.
	userCtx = "userId"//ключ, по которому мы будем хранить ID пользователя в контексте Gin.
)

func (h *Handler) userIdentity(c *gin.Context) {
	header := c.GetHeader(authorizationHeader) // передаем токен
	if header == "" {
		newErrorResponse(c, http.StatusUnauthorized, "empty auth header")
		return 
	}

	headerParts := strings.Split(header, " ")//режет строку по пробелу
	if len(headerParts) !=2 {
		newErrorResponse(c, http.StatusUnauthorized, "invalid auth header")
		return //если не 2 части 
	}

	userId, err := h.services.Authorization.ParseToken(headerParts[1])// расшифровывает токен, проверяет подпись (не подделан ли он) и достает оттуда userId
	if err != nil {
		newErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	c.Set(userCtx, userId)//может вызвать c.Get("userId") и узнать, кто именно делает запрос
}

func getUserId(c *gin.Context) (int, error) {//Она возвращает id пользователя и ошибку (если его нет)
	id, ok := c.Get(userCtx)
	if !ok {
		newErrorResponse(c, http.StatusInternalServerError, "user id not found")
		return 0, errors.New("user id not found")
	}
	idInt, ok := id.(int)
	if !ok {
		newErrorResponse(c, http.StatusInternalServerError, "user id is of invalid type")
		return 0, errors.New("user id not found")
	}//Если это не int (например, кто-то положил туда строку), возвращаем ошибку

	return idInt, nil
}