"""Aiogram 3 Telegram bot for OSINT Dominion ARES.

Spec: §4 Telegram Bot client access
"""

from __future__ import annotations

import asyncio
import os

import httpx

API_URL = os.getenv("GO_API_URL", "http://localhost:8080")


async def main() -> None:
    token = os.getenv("TELEGRAM_BOT_TOKEN")
    if not token:
        print("TELEGRAM_BOT_TOKEN not set — bot disabled")
        return

    try:
        from aiogram import Bot, Dispatcher, types
        from aiogram.filters import Command
    except ImportError:
        print("Install aiogram: pip install aiogram>=3.0")
        return

    bot = Bot(token=token)
    dp = Dispatcher()

    @dp.message(Command("start"))
    async def start(msg: types.Message) -> None:
        await msg.answer("OSINT Dominion ARES bot. /investigate <target>")

    @dp.message(Command("investigate"))
    async def investigate(msg: types.Message) -> None:
        parts = (msg.text or "").split(maxsplit=1)
        if len(parts) < 2:
            await msg.answer("Usage: /investigate <target>")
            return
        target = parts[1]
        async with httpx.AsyncClient(timeout=60) as client:
            r = await client.post(f"{API_URL}/api/v1/investigations", json={"title": "TG", "target": target})
            inv = r.json()
            inv_id = inv.get("id", "")
            await client.post(f"{API_URL}/api/v1/investigations/{inv_id}/run")
        await msg.answer(f"Investigation started: {inv_id}\nTarget: {target}")

    await dp.start_polling(bot)


if __name__ == "__main__":
    asyncio.run(main())
