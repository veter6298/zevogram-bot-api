# ZevoGram Bot API

Полноценный HTTP Bot API сервис для локального MTProto-сервера ZevoGram.
Совместим с обычными библиотеками Telegram-ботов: достаточно подменить base URL
на адрес этого сервиса.

Репозиторий содержит **отдельный Go-сервис** (`cmd/zevogram-bot-api`) с полным
реестром методов и модульных групп. Сервис поднимает собственный слушатель и
передаёт вызовы каноническому источнику данных Bot API — встроенному шлюзу
`telesrv`, который использует ту же базу, durable-очередь обновлений и
MTProto-шлюз, что и клиенты. Таким образом State ботов не дублируется, а
развёртывание API можно масштабировать отдельно от MTProto.

- **Рабочий адрес:** `http://144.31.34.156:2402`
- **Формат токена:** `<bot_id>:<bot_secret>` (как у официального Bot API, но секрет
  хранится в локальной базе ZevoGram)
- **Формат вызова:** `POST http://144.31.34.156:2402/bot<TOKEN>/<METHOD>`
- **Скачивание файлов:** `GET http://144.31.34.156:2402/file/bot<TOKEN>/<file_path>`
- **Методов:** 46 + файловый маршрут; `answerShippingQuery` намеренно возвращает `501`

Подробный справочник: [RU](docs/bot-api.ru.md) · [EN](docs/bot-api.en.md).

## Что внутри

| Подсистема | Что даёт |
|---|---|
| Транспорт | `GET`/`POST`, JSON / `x-www-form-urlencoded` / `multipart`, лимит 25 MiB на файл |
| Аутентификация | токен в пути `bot<id>:<secret>`, ошибки `401 ACCESS_TOKEN_INVALID` |
| Обновления | `getUpdates` (long polling), `setWebhook`/`deleteWebhook`/`getWebhookInfo`, `dropPendingUpdates`, фильтр `allowed_updates`, retention 24h |
| Сообщения | `sendMessage`, `sendRichMessage`, rich-блоки, entities/parse_mode, reply-параметры, silent, эффекты |
| Медиа |Photo/Animation/Audio/Document/Sticker/Video/VideoNote/Voice/LivePhoto, Contact/Location/Venue |
| Ephemeral | отправка, правка текста/медиа/caption/reply markup, удаление |
| Правка и удаление | `editMessageText`, `editMessageCaption`, `editMessageReplyMarkup`, `deleteMessage`, inline-варианты |
| Callback и UI | `answerCallbackQuery`, `setChatMenuButton`, `getChatMenuButton`, `setUserEmojiStatus` |
| Web Apps / inline | `answerWebAppQuery`, `savePreparedInlineMessage` |
| Подарки и Stars | `getAvailableGifts`, `sendGift`, `giftPremiumSubscription`, `sendInvoice`, `refundStarPayment`, `answerPreCheckoutQuery` |
| Файлы | `getFile` и публичный маршрут `/file/bot<TOKEN>/...` |
| Ошибки | маркеры в верхнем регистре, HTTP-код дублируется в `error_code` |

## Быстрый старт

```bash
# IP-бота из базы ZevoGram и его token_secret
TOKEN='1780243231:<BOT_SECRET>'
BASE="http://144.31.34.156:2402/bot${TOKEN}"

curl -s "$BASE/getMe"
curl -s -X POST -H 'Content-Type: application/json' \
  -d '{"chat_id":1780243200,"text":"Привет из ZevoGram Bot API"}' \
  "$BASE/sendMessage"
```

Успешный ответ:

```json
{"ok":true,"result":{"message_id":1,"chat":{"id":1780243200,"type":"private"}}}
```

Ошибка:

```json
{"ok":false,"error_code":400,"description":"CHAT_ID_INVALID"}
```

### Подключение библиотек

```python
# aiogram 3
from aiogram import Bot
from aiogram.client.session.aiohttp import AiohttpSession
from aiogram.client.telegram import TelegramAPIServer

session = AiohttpSession(api=TelegramAPIServer.from_base("http://144.31.34.156:2402"))
bot = Bot(token="1780243231:<BOT_SECRET>", session=session)
```

```python
# python-telegram-bot v21
from telegram import Bot
from telegram.request import HTTPXRequest

request = HTTPXRequest(
    base_url="http://144.31.34.156:2402/bot",
    base_file_url="http://144.31.34.156:2402/file/bot",
)
bot = Bot("1780243231:<BOT_SECRET>", request=request)
```

```ts
// grammY
const bot = new Bot("1780243231:<BOT_SECRET>");
bot.api.config.use((prev, method, payload, signal) =>
  prev(method, payload, { ...signal, apiRoot: "http://144.31.34.156:2402/bot" }));
```

## Как устроено

```
MTProto-клиенты ──> telesrv (DC 2, :2398)
                        │
                        ├── internal/botapi  ──> :2402  (этот сервис)
                        ├── Admin API        ──> 127.0.0.1:2599
                        ├── OTP webhook      ──> 127.0.0.1:2801
                        └── Admin UI         ──> 0.0.0.0:2600
```

Bot API — встроенный HTTP-шлюз `telesrv`. Он подключается к тем же сервисам
`bots`, `users`, `webapps`, `invoices` и `gateway`, что и MTProto-обработчики,
поэтому подарки, звёзды, стикеры и обновления согласованы с клиентами.

### Два режима развёртывания

1. **Встроенный шлюз (сейчас включён на сервере).** `telesrv` сам слушает
   `0.0.0.0:2402`. Это рабочий endpoint `http://144.31.34.156:2402`.
2. **Отдельный Go-сервис из этого репозитория.** Поднимается на своём порту и
   проксирует запросы во встроенный шлюз. Полезно, когда Bot API нужно
   масштабировать или вынести за reverse proxy независимо от MTProto.

```bash
ZEVO_BOT_API_LISTEN=0.0.0.0:2403 \
ZEVO_BOT_API_UPSTREAM=http://127.0.0.1:2402 \
go run ./cmd/zevogram-bot-api
```

Проверка: `curl -s http://127.0.0.1:2403/healthz`. Неизвестные методы и
намеренно отключённый `answerShippingQuery` получают `501 METHOD_NOT_FOUND`
ещё до проксирования; все остальные вызовы (включая `/file/bot...`) проходят
прозрачно. Токен остаётся в URL и не попадает в логи сервиса.

### Переменные окружения

| Переменная | Значение на сервере | Назначение |
|---|---|---|
| `TELESRV_BOT_API_ADDR` | `0.0.0.0:2402` | слушатель встроенного шлюза; пустое значение отключает его |
| `TELESRV_BOT_API_PUBLIC_URL` | `http://144.31.34.156:2402` | адрес, который показывается в BotFather |
| `TELESRV_BOT_API_WEBHOOK_ALLOW_PRIVATE_NETWORKS` | `false` | запрет webhook'ов на внутренние адреса |
| `TELESRV_BOT_API_UPDATE_RETENTION` | `24h` | срок жизни необработанных обновлений |
| `ZEVO_BOT_API_LISTEN` | `:2403` (по умолчанию) | слушатель отдельного Go-сервиса |
| `ZEVO_BOT_API_UPSTREAM` | `http://127.0.0.1:2402` | канонический шлюз, куда проксируются вызовы |

Конфиг сервера: `/root/gramsrv/.env`, юнит: `telesrv.service`, порт `2402/tcp`
открыт в UFW. Встроенный шлюз поднимается при старте `telesrv`; отдельный
процесс из этого репозитория включать необязательно.

## Проверка сервиса

На живой установке выполнены проверки:

| Проверка | Результат |
|---|---|
| `getMe`, `getMyCommands`, `getWebhookInfo`, `getChatMenuButton` | `ok:true` |
| `getAvailableGifts`, `getFile` | `ok:true`, каталог подарков и файлы доступны |
| `getUpdates` | `ok:true`, очередь пуста |
| `setMyCommands` → `getMyCommands` → `deleteMyCommands` | `ok:true` |
| `sendMessage` → `editMessageText` → `sendChatAction` → `deleteMessage` | `ok:true`, сообщение удалено после теста |
| Неверный токен | `401 ACCESS_TOKEN_INVALID` |

Локальная проверка (из корня репозитория):

```bash
export BOT_API_URL=http://144.31.34.156:2402
export BOT_TOKEN='1780243231:<BOT_SECRET>'
export TEST_CHAT_ID=1780243200
go run ./cmd/zevogram-bot-api-check
```

Утилита проверяет все группы методов и печатает таблицу с результатами `OK`/`FAIL`.

## Безопасность

- Токен в URL — это credential; не логируйте полный путь запроса.
- Секрет бота хранится в таблице `bots.token_secret`; при утечке замените его
  через административный API и перезапустите бота.
- Webhook по умолчанию разрешён только на публичные IP; включать
  `TELESRV_BOT_API_WEBHOOK_ALLOW_PRIVATE_NETWORKS` можно только для доверенных ботов.
- Порт `2402` открыт наружу намеренно: доступ защищён токеном. Если нужен TLS,
  поставьте reverse proxy и укажите его публичный адрес в
  `TELESRV_BOT_API_PUBLIC_URL`.
- Админ API (`2599`) и OTP webhook (`2801`) остаются только на loopback.

## Структура репозитория

```
zevogram-bot-api/
├── README.md                      — этот файл
├── docs/
│   ├── bot-api.ru.md              — полный справочник методов (RU)
│   └── bot-api.en.md              — полный справочник методов (EN)
├── examples/
│   ├── curl.sh                    — smoke-тест через curl
│   └── aiogram.py                 — минимальный бот на aiogram 3
├── .env.example                   — переменные окружения шлюза
├── internal/gateway/              — отдельный Go-сервис: реестр методов и proxy
├── cmd/zevogram-bot-api/          — точка входа отдельного сервиса
└── cmd/zevogram-bot-api-check/    — Go-утилита проверки всех модулей
```

Каноническая реализация обработчиков живёт в закрытом репозитории сервера:
`gramsrv/internal/botapi`. Этот репозиторий содержит самостоятельный сервис,
полный реестр методов, документацию, примеры и инструменты эксплуатации.

## Ссылки

- Сервер: `144.31.34.156:2398`, DC `2`, fingerprint `0xcfc2bc1ce888609f`
- Админка: `http://144.31.34.156:2600`
- Сайт: `https://zevo.me/`
- Бот-верификатор OTP: `@ZevoCodeBot`
