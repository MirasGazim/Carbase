package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAddMessage(t *testing.T) {
	messageService := NewMessageService()
	msg := "Hello world"

	newMsg := messageService.AddMsg(msg)

	assert.Equal(t, msg, newMsg.Message)
}
