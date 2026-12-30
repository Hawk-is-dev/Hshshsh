// Package bot updates leta hai aur commands chalata hai.
package bot

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"music-bot/internal/telegram"
)

type Bot struct {
	tg       *telegram.Client
	username string
	started  time.Time
}

func New(tg *telegram.Client) *Bot { return &Bot{tg: tg, started: time.Now()} }

func (b *Bot) Run(ctx context.Context) error {
	var me struct {
		Username string `json:"username"`
	}
	if err := b.tg.Call(ctx, "getMe", map[string]any{}, &me); err != nil {
		return fmt.Errorf("token check fail: %w", err)
	}
	b.username = me.Username
	slog.Info("bot chalu", "username", me.Username)

	var wg sync.WaitGroup
	defer wg.Wait()
	slots := make(chan struct{}, 64) // ek saath max 64 commands
	var offset int64

	for ctx.Err() == nil {
		var updates []telegram.Update
		err := b.tg.Call(ctx, "getUpdates", map[string]any{
			"offset": offset, "timeout": 50, "allowed_updates": []string{"message"},
		}, &updates)
		if err != nil {
			if ctx.Err() == nil {
				slog.Error("updates nahi mile", "error", err)
				select {
				case <-ctx.Done():
				case <-time.After(3 * time.Second):
				}
			}
			continue
		}
		for _, u := range updates {
			offset = u.ID + 1
			if u.Message == nil {
				continue
			}
			slots <- struct{}{}
			wg.Add(1)
			go func(m *telegram.Message) {
				defer func() {
					// ek command crash ho to poora bot band na ho
					if r := recover(); r != nil {
						slog.Error("panic", "error", r, "stack", string(debug.Stack()))
					}
					<-slots
					wg.Done()
				}()
				c, cancel := context.WithTimeout(ctx, 30*time.Second)
				defer cancel()
				if err := b.handle(c, m); err != nil {
					slog.Error("command fail", "chat", m.Chat.ID, "error", err)
				}
			}(u.Message)
		}
	}
	return nil
}

// command "/play@MyBot gaana" se "play" nikalta hai.
func (b *Bot) command(text string) string {
	f := strings.Fields(text)
	if len(f) == 0 || !strings.HasPrefix(f[0], "/") {
		return ""
	}
	name, target, found := strings.Cut(f[0][1:], "@")
	if found && !strings.EqualFold(target, b.username) {
		return ""
	}
	return strings.ToLower(name)
}
