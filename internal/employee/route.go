// routes.go
package employee

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.Engine, controller *Controller) {
	api := r.Group("/api/v1")
	{
		emp := api.Group("/employees")
		{
			emp.POST("", controller.Create)
			emp.GET("", controller.GetAll)
			emp.GET("/:id", controller.GetByID)
			emp.PUT("/:id", controller.Update)
			emp.DELETE("/:id", controller.Delete)
		}
	}
}