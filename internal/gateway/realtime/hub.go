package realtime

import "time"

type TrackerHub interface {
	Register(client *WSClient)
	Unregister(client *WSClient)
	Broadcast(msg TrackerMessage)
	Run()
}

type TrackerMessage struct {
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	Lat       float64   `json:"lat"`
	Lng       float64   `json:"lng"`
	Accuracy  float64   `json:"accuracy"`
	Battery   int       `json:"battery"`
	Timestamp time.Time `json:"timestamp"`
	IsInArea  bool      `json:"is_in_area"`
	KebunID   string    `json:"kebun_id,omitempty"`
}

type WSClient struct {
	UserID string
	Send   chan TrackerMessage
	Done   chan struct{}
}

func NewWSClient(userID string) *WSClient {
	return &WSClient{
		UserID: userID,
		Send:   make(chan TrackerMessage, 64),
		Done:   make(chan struct{}),
	}
}
