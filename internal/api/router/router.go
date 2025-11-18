package router

import (
	"reborn/internal/api/middleware"
	v1 "reborn/internal/api/v1"

	"github.com/gin-gonic/gin"
)

func InitRouter() *gin.Engine {
	r := gin.New()

	//global middleware
	r.Use(gin.Recovery())
	r.Use(middleware.LoggerMiddleware())
	r.Use(middleware.CORSMiddleware())

	//api v1 group
	apiV1 := r.Group("/api/v1")
	{
		deviceGroup := apiV1.Group("device")
		{
			deviceGroup.GET("/list", v1.GetAllDevices)
			deviceGroup.POST("/register", v1.RegisterDevice)

			deviceGroup.GET("/id/:id", v1.GetDeviceByID)
			deviceGroup.PUT("/id/:id", v1.UpdateDeviceByID)
			deviceGroup.DELETE("/id/:id", v1.DeleteDeviceByID)
		}
	}

	return r
}
