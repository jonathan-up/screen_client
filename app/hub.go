package app

import (
	"encoding/base64"
	"github.com/gorilla/websocket"
	"github.com/labstack/gommon/log"
)

type Hub struct {
	// 客户端列表，这里常用的操作是删除和增加 所以不是用的线性表而是一个哈希表
	Clients map[*websocket.Conn]bool

	// 注册通道： 用于携程通信
	RegisterChain chan *websocket.Conn

	// 注销通道：用于携程通信
	UnregisterChain chan *websocket.Conn

	// 广播
	BroadcastChain chan []byte
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.RegisterChain:
			h.Clients[client] = true
			log.Infof("%s connected!", client.RemoteAddr().String())

		case client := <-h.UnregisterChain:
			_ = client.Close()
			log.Infof("%s disconnected!", client.RemoteAddr().String())
			delete(h.Clients, client)

		case msg := <-h.BroadcastChain:
			for conn := range h.Clients {
				_ = conn.WriteMessage(websocket.TextMessage, []byte(base64.StdEncoding.EncodeToString(msg)))
			}
		}
	}
}

func NewHub() *Hub {
	return &Hub{
		Clients:         make(map[*websocket.Conn]bool),
		RegisterChain:   make(chan *websocket.Conn),
		UnregisterChain: make(chan *websocket.Conn),
		BroadcastChain:  make(chan []byte),
	}
}
