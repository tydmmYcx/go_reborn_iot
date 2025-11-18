package main

import "reborn/internal/api/router"

func main() {
	r := router.InitRouter()

	r.Run("0.0.0.0:8500")
}
