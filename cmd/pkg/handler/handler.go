package handler

import (
	"github.com/Diy005/todo-app/cmd/pkg/service"
	"github.com/gin-gonic/gin"
)

type Handler struct{
	services *service.Service
}

func NewHandler(services *service.Service) *Handler{
	return &Handler{services: services}
}

func (h *Handler) InitRoutes() *gin.Engine{
	router := gin.New()//Создает нового "пустого" роутера

	auth:= router.Group("/auth")// Группа маршрутов для входа/регистрации. Префикс /auth. Внутри — два метода POST.
	{
		auth.POST("/sign-up", h.signUp)
		auth.POST("/sign-in", h.signIn)
	}

	api:= router.Group("/api", h.userIdentity)//Группа маршрутов для всего API. Обратите внимание на h.userIdentity — это подключает "охранника". Теперь каждый запрос внутри /api будет сначала проверять токен.
	{
		lists := api.Group("/lists")
		{
			lists.POST("/", h.createList)
			lists.GET("/", h.getALLLists)
			lists.GET("/:id", h.getListById)
			lists.PUT("/:id", h.updateList)
			lists.DELETE("/:id", h.deleteList)

			items := lists.Group("/:id/items")
			{
				items.POST("/", h.createItem)
				items.GET("/", h.getALLItems)
			}
		}

		items := api.Group("items")
		{
				items.GET("/:item_id", h.getItemById)
				items.PUT("/:item_id", h.updateItem)
				items.DELETE("/:item_id", h.deleteItem)
			
		}
	}

	return router
}