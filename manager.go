package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var (
	websocketUpgrader = websocket.Upgrader{
		CheckOrigin: checkOrigin,
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
)

type Manager struct {
	clients ClientList
	sync.RWMutex

	handlers map[string]EventHandler
}

func NewManager() *Manager {

	m := &Manager{
		clients:  make(ClientList),
		handlers: make(map[string]EventHandler),
	}

	m.setupEventHadlers()

	return m
}

func (m *Manager) setupEventHadlers() {
	m.handlers[EventSendMesage] = SendMessage // placeholder for now
}

func SendMessage(event Event, c *Client) error {
	fmt.Println(event)

	return nil
}

func (m *Manager) RouteEvent(event Event, c *Client) error {
	if handler, ok := m.handlers[event.Type]; ok {
		if err := handler(event, c); err != nil {
			return err
		}
		return nil
	} else {
		return errors.New("there is no such event type ")
	}
}

func (m *Manager) serveWS(w http.ResponseWriter, r *http.Request) {
	log.Println("new connection")

	//upgrade http connection to websocket

	conn, err := websocketUpgrader.Upgrade(w, r, nil)

	if err != nil {
		log.Println("Upgrade error : ", err)
		return

	}
	// defer conn.Close()

	client := NewClient(conn, m)

	m.addClient(client)

	go client.ReadMessages()

	go client.WriteMessages()

}

func (m *Manager) addClient(c *Client) {
	m.Lock()
	defer m.Unlock()
	// if _ , ok := m.clients[c]; ok {
	// }
	m.clients[c] = true

}

func (m *Manager) removeClient(c *Client) {
	m.Lock()
	defer m.Unlock()

	if _, ok := m.clients[c]; ok {
		c.connection.Close()
		delete(m.clients, c)
	}
}

func checkOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")

	switch origin {
	case "http://localhost:8080":
		return true

	default : 
		return false 
	}
	// return false 
}
