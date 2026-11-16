package service

type Message struct {
	Message string
}

type MessageService struct {
	messages []Message
}

func NewMessageService() *MessageService {
	return &MessageService{}
}

func (s *MessageService) AddMsg(msg string) Message {
	return Message{}
	// newMsg := Message{Message: msg}
	// s.messages = append(s.messages, newMsg)
	// return newMsg
}
