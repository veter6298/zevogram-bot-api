#!/usr/bin/env bash
set -euo pipefail

: "${BOT_API_URL:=http://144.31.34.156:2402}"
: "${BOT_TOKEN:?set BOT_TOKEN to <bot_id>:<bot_secret>}"
: "${TEST_CHAT_ID:=1780243200}"

base="${BOT_API_URL}/bot${BOT_TOKEN}"

call() {
  local method="$1" payload="${2:-{\}}"
  printf '%-24s ' "$method"
  curl -sS --max-time 20 -X POST -H 'Content-Type: application/json' \
    -d "$payload" "${base}/${method}"
  printf '\n'
}

call getMe
call getMyCommands
call getWebhookInfo
call getChatMenuButton
call getAvailableGifts
call getUpdates

call setMyCommands '{"commands":[{"command":"zevo","description":"ZevoGram Bot API"}]}'
call getMyCommands
call deleteMyCommands

sent=$(call sendMessage "{\"chat_id\":${TEST_CHAT_ID},\"text\":\"ZevoGram Bot API smoke test\"}")
message_id=$(printf '%s' "$sent" | sed -n 's/.*"message_id":\([0-9]*\).*/\1/p')
if [[ -n "$message_id" ]]; then
  call editMessageText "{\"chat_id\":${TEST_CHAT_ID},\"message_id\":${message_id},\"text\":\"ZevoGram Bot API smoke test (edited)\"}"
  call sendChatAction "{\"chat_id\":${TEST_CHAT_ID},\"action\":\"typing\"}"
  call deleteMessage "{\"chat_id\":${TEST_CHAT_ID},\"message_id\":${message_id}}"
fi
