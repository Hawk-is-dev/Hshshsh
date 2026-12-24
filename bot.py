import asyncio, logging, os, tempfile
from pathlib import Path

import yt_dlp
from telethon import TelegramClient, events

logging.basicConfig(level=logging.INFO)

TOKEN = os.environ["BOT_TOKEN"]
OWNER_ID = int(os.environ["OWNER_ID"])
API_ID = int(os.environ["API_ID"])
API_HASH = os.environ["API_HASH"]
LIMIT = 2000 * 1024 * 1024  # MTProto upload limit (~2GB)
lock = asyncio.Lock()     # ek time pe ek download


def fetch(url: str, folder: str) -> Path | None:
    opts = {
        "outtmpl": f"{folder}/%(id).50s.%(ext)s",
        "format": "bv*+ba/b",
        "format_sort": ["res:720", "vcodec:h264", "acodec:aac"],
        "postprocessors": [{"key": "FFmpegVideoRemuxer", "preferedformat": "mp4"}],
        "merge_output_format": "mp4",
        "noplaylist": True,
        "max_filesize": LIMIT,
        "quiet": True,
    }
    with yt_dlp.YoutubeDL(opts) as ydl:
        ydl.download([url])
    files = [f for f in Path(folder).iterdir() if f.suffix != ".part"]
    return max(files, key=lambda f: f.stat().st_size) if files else None


bot = TelegramClient("bot", API_ID, API_HASH)


@bot.on(events.NewMessage(pattern=r"^/start"))
async def start(event):
    await event.reply(f"Bhejo: /download <link>\nAapki user ID: {event.sender_id}")


@bot.on(events.NewMessage(pattern=r"^/download(?:\s+(\S+))?"))
async def download(event):
    if event.sender_id != OWNER_ID:
        return await event.reply("Ye private bot hai.")
    url = event.pattern_match.group(1)
    if not url or not url.startswith(("http://", "https://")):
        return await event.reply("Aise bhejo: /download https://...")

    status = await event.reply("Download ho raha hai...")
    async with lock:
        with tempfile.TemporaryDirectory() as folder:
            try:
                path = await asyncio.to_thread(fetch, url, folder)
                if path is None or path.stat().st_size > LIMIT:
                    return await status.edit("Video 2GB se badi hai ya mili nahi.")
                await status.edit("Upload ho raha hai...")
                await bot.send_file(event.chat_id, str(path), supports_streaming=True, force_document=False)
                await status.delete()
            except Exception as e:
                logging.exception("download failed")
                await status.edit(f"Nahi hua: {str(e)[:300]}")


bot.start(bot_token=TOKEN)
bot.run_until_disconnected()
