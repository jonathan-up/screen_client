package main

import (
	"github.com/labstack/echo/v4"
	"screen_client/app"
	"screen_client/app/handlers"
)

func main() {

	go app.HUB.Run()
	go app.NetStuff()

	// Receive image data from channel
	go func() {
		for {
			select {
			case data := <-app.ChainImageData:
				app.HUB.BroadcastChain <- data
			}
		}
	}()

	e := echo.New()
	e.GET("/ws", handlers.WsHandler)
	e.Static("/", "./public")
	e.Logger.Fatal(e.Start(":8080"))
}
