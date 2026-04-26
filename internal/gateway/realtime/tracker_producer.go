package realtime

import (
	"github.com/sirupsen/logrus"
)

type trackerHubImpl struct {
	clients    map[*WSClient]bool
	broadcast  chan TrackerMessage
	register   chan *WSClient
	unregister chan *WSClient
	Log        *logrus.Logger
}

func NewTrackerHub(log *logrus.Logger) TrackerHub {
	return &trackerHubImpl{
		clients:    make(map[*WSClient]bool),
		broadcast:  make(chan TrackerMessage, 256),
		register:   make(chan *WSClient),
		unregister: make(chan *WSClient),
		Log:        log,
	}
}

func (h *trackerHubImpl) Register(client *WSClient) {
	h.register <- client
}

func (h *trackerHubImpl) Unregister(client *WSClient) {
	h.unregister <- client
}

func (h *trackerHubImpl) Broadcast(msg TrackerMessage) {
	select {
	case h.broadcast <- msg:
	default:
		h.Log.Warn("tracker hub broadcast channel full, dropping message")
	}
}

func (h *trackerHubImpl) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			h.Log.Debugf("tracker hub: client registered userID=%s total=%d", client.UserID, len(h.clients))

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)
				h.Log.Debugf("tracker hub: client unregistered userID=%s total=%d", client.UserID, len(h.clients))
			}

		case msg := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.Send <- msg:
				default:
					delete(h.clients, client)
					close(client.Send)
					h.Log.Warnf("tracker hub: slow client removed userID=%s", client.UserID)
				}
			}
		}
	}
}
