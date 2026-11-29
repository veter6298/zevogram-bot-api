import os

from aiogram import Bot, Dispatcher, F
from aiogram.client.session.aiohttp import AiohttpSession
from aiogram.client.telegram import TelegramAPIServer
from aiogram.types import Message

API_URL = os.getenv("BOT_API_URL", "http://144.31.34.156:2402")
TOKEN = os.environ["BOT_TOKEN"]

session = AiohttpSession(api=TelegramAPIServer.from_base(API_URL))
bot = Bot(token=TOKEN, session=session)
dp = Dispatcher()


@dp.message(F.text == "/start")
async def start(message: Message) -> None:
    await message.answer("Привет из ZevoGram Bot API!")


if __name__ == "__main__":
    dp.run_polling(bot)
