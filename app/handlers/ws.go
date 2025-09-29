package handlers

import (
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
	"screen_client/app"
)

var (
	upgrader = websocket.Upgrader{}
)

// keep the connection
// no heartbeat. send image every time
func keep(ws *websocket.Conn) {

	defer func() {
		app.HUB.UnregisterChain <- ws
	}()

	for {
		_, _, err := ws.ReadMessage()
		if err != nil {
			break
		}
	}
}

func WsHandler(c echo.Context) error {
	ws, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}

	app.HUB.RegisterChain <- ws

	go keep(ws)
	return err
}
