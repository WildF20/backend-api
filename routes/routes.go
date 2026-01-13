package routes

import (
	"santrikoding/backend-api/controllers"
	"santrikoding/backend-api/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {

	//initialize gin
	router := gin.Default()

	// api group
	api := router.Group("/api")
	{
		// route register
		api.POST("/register", controllers.Register)

		// route login
		api.POST("/login", controllers.Login)

		// users group with auth middleware
		users := api.Group("/users", middlewares.AuthMiddleware())
		{
			// route users
			users.GET("", controllers.FindUsers)

			// route user create
			users.POST("", controllers.CreateUser)

			// route user by id
			users.GET("/:id", controllers.FindUserById)

			// route user update
			users.PUT("/:id", controllers.UpdateUser)

			// route user delete
			users.DELETE("/:id", controllers.DeleteUser)
		}
	}

	return router
}
