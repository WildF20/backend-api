package routes

import (
	"santrikoding/backend-api/controllers"
	"santrikoding/backend-api/middlewares"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {

	//initialize gin
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:  []string{"*"},
		AllowMethods:  []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:  []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders: []string{"Content-Length"},
	}))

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
