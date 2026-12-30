package bot

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"music-bot/internal/telegram"
)

const helpHTML = `<h2>🎵 Music Bot</h2>
<p>Abhi ye commands chalte hain:</p>
<table bordered striped>
<tr><th>Command</th><th>Kaam</th></tr>
<tr><td>/ping</td><td>Bot ki speed</td></tr>
<tr><td>/stats</td><td>Bot ki jaankari</td></tr>
<tr><td>/help</td><td>Ye list</td></tr>
</table>
<footer>Music commands jald aa rahe hain.</footer>`

const helpPlain = "Commands: /ping, /stats, /help. Music jald aa raha hai."

func (b *Bot) handle(ctx context.Context, m *telegram.Message) error {
	switch b.command(m.Text) {
	case "start", "help":
		_, err := b.tg.SendRich(ctx, m, helpHTML, helpPlain)
		return err
	case "ping":
		start := time.Now()
		id, err := b.tg.SendRich(ctx, m, "<p>Pinging...</p>", "Pinging...")
		if err != nil {
			return err
		}
		ms := time.Since(start).Milliseconds()
		return b.tg.EditRich(ctx, m.Chat.ID, id, fmt.Sprintf("<h3>🏓 Pong</h3><p><b>%d ms</b></p>", ms))
	case "stats":
		var mem runtime.MemStats
		runtime.ReadMemStats(&mem)
		up := time.Since(b.started).Round(time.Second)
		ram := mem.Sys / 1024 / 1024
		html := fmt.Sprintf("<h3>📊 Stats</h3><table bordered><tr><td>Uptime</td><td>%s</td></tr><tr><td>RAM</td><td>%d MB</td></tr></table>", up, ram)
		_, err := b.tg.SendRich(ctx, m, html, fmt.Sprintf("Uptime %s, RAM %d MB", up, ram))
		return err
	}
	return nil
}
