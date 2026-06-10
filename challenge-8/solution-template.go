// Package challenge8 contains the solution for Challenge 8: Chat Server with Channels.
package challenge8

import (
	"errors"
	"fmt"
	"sync"
	// Add any other necessary imports
)

type connectStatus string

var (
	connected    connectStatus = "connected"
	disconnected connectStatus = "disconnected"
)

// Client represents a connected chat client
type Client struct {
	// TODO: Implement this struct
	// Hint: username, message channel, mutex, disconnected flag
	Username  string
	messageCh chan string
	mu        sync.Mutex
	status    connectStatus
}

// Send sends a message to the client
func (c *Client) Send(message string) {
	// TODO: Implement this method
	// Hint: thread-safe, non-blocking send
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.status == connected {
		select {
		case c.messageCh <- message:
			return
		default:
			return
		}
	}
}

// Receive returns the next message for the client (blocking)
func (c *Client) Receive() string {
	// TODO: Implement this method
	// Hint: read from channel, handle closed channel
	message := <-c.messageCh
	return message
}

// ChatServer manages client connections and message routing
type ChatServer struct {
	// TODO: Implement this struct
	// Hint: clients map, mutex
	clients map[string]*Client
	mu      sync.Mutex
}

// NewChatServer creates a new chat server instance
func NewChatServer() *ChatServer {
	// TODO: Implement this function
	clients := make(map[string]*Client)
	return &ChatServer{
		clients: clients,
	}
}

// Connect adds a new client to the chat server
func (s *ChatServer) Connect(username string) (*Client, error) {
	// TODO: Implement this method
	// Hint: check username, create client, add to map
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.clients[username]; ok {
		return nil, ErrUsernameAlreadyTaken
	}
	clientCh := make(chan string, 100)
	client := Client{Username: username, messageCh: clientCh, status: connected}
	s.clients[username] = &client
	return &client, nil
}

// Disconnect removes a client from the chat server
func (s *ChatServer) Disconnect(client *Client) {
	// TODO: Implement this method
	// Hint: remove from map, close channels
	defer close(client.messageCh)
	s.mu.Lock()
	client.status = disconnected
	delete(s.clients, client.Username)
	s.mu.Unlock()
}

// Broadcast sends a message to all connected clients
func (s *ChatServer) Broadcast(sender *Client, message string) {
	// TODO: Implement this method
	// Hint: format message, send to all clients
	s.mu.Lock()
	clientsSlice := make([]*Client, 0, len(s.clients))
	for _, client := range s.clients {
		clientsSlice = append(clientsSlice, client)
	}
	s.mu.Unlock()
	formatted := fmt.Sprintf("[%s]: %s", sender.Username, message)
	for _, client := range clientsSlice {
		go client.Send(formatted)
	}
}

// PrivateMessage sends a message to a specific client
func (s *ChatServer) PrivateMessage(sender *Client, recipient string, message string) error {
	// TODO: Implement this method
	// Hint: find recipient, check errors, send message
	if sender.status == disconnected {
		return ErrClientDisconnected
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if reader, ok := s.clients[recipient]; ok {
		if reader.status == disconnected {
			return ErrClientDisconnected
		}
		reader.Send(message)
		return nil
	}
	return ErrRecipientNotFound
}

// Common errors that can be returned by the Chat Server
var (
	ErrUsernameAlreadyTaken = errors.New("username already taken")
	ErrRecipientNotFound    = errors.New("recipient not found")
	ErrClientDisconnected   = errors.New("client disconnected")
	// Add more error types as needed
)
