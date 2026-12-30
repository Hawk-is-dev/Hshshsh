package telegram

import (
	"context"
	"errors"
)

// SendRich rich message bhejta hai. Telegram HTML reject kare to saada text jaata hai.
func (c *Client) SendRich(ctx context.Context, m *Message, html, plain string) (int64, error) {
	p := map[string]any{"chat_id": m.Chat.ID, "rich_message": map[string]any{"html": html}}
	if m.IsTopic {
		p["message_thread_id"] = m.ThreadID
	}
	var sent Message
	err := c.Call(ctx, "sendRichMessage", p, &sent)
	var ae *APIError
	if errors.As(err, &ae) && ae.Code == 400 {
		delete(p, "rich_message")
		p["text"] = plain
		err = c.Call(ctx, "sendMessage", p, &sent)
	}
	return sent.ID, err
}

func (c *Client) EditRich(ctx context.Context, chatID, msgID int64, html string) error {
	return c.Call(ctx, "editMessageText", map[string]any{
		"chat_id": chatID, "message_id": msgID,
		"rich_message": map[string]any{"html": html},
	}, nil)
}
