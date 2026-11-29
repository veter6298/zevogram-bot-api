package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type apiResponse struct {
	OK          bool            `json:"ok"`
	Result      json.RawMessage `json:"result"`
	Description string          `json:"description"`
	ErrorCode   int             `json:"error_code"`
}

type client struct {
	base   string
	token  string
	http   *http.Client
	failed bool
}

func newClient() *client {
	base := strings.TrimRight(os.Getenv("BOT_API_URL"), "/")
	if base == "" {
		base = "http://144.31.34.156:2402"
	}
	token := os.Getenv("BOT_TOKEN")
	if token == "" {
		fmt.Fprintln(os.Stderr, "BOT_TOKEN is required (<bot_id>:<bot_secret>)")
		os.Exit(2)
	}
	return &client{
		base:  base,
		token: token,
		http:  &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *client) call(method string, payload map[string]any) apiResponse {
	body := []byte("{}")
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			panic(err)
		}
		body = encoded
	}
	url := c.base + "/bot" + c.token + "/" + method
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		panic(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		fmt.Printf("  transport error: %v\n", err)
		c.failed = true
		return apiResponse{}
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out apiResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		fmt.Printf("  bad JSON (%d): %s\n", resp.StatusCode, strings.TrimSpace(string(raw)))
		c.failed = true
		return apiResponse{}
	}
	return out
}

func (c *client) check(name, method string, payload map[string]any, wantStatus int) apiResponse {
	resp := c.call(method, payload)
	ok := resp.OK
	if wantStatus > 0 {
		ok = resp.ErrorCode == wantStatus && !resp.OK
	}
	status := "OK"
	if !ok {
		status = "FAIL"
		c.failed = true
	}
	detail := string(resp.Result)
	if !resp.OK {
		detail = fmt.Sprintf("HTTP %d %s", resp.ErrorCode, resp.Description)
	}
	if len(detail) > 120 {
		detail = detail[:120] + "..."
	}
	fmt.Printf("%-6s %-28s %s\n", status, name, detail)
	return resp
}

func chatID() int64 {
	raw := os.Getenv("TEST_CHAT_ID")
	if raw == "" {
		raw = "1780243200"
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		fmt.Fprintln(os.Stderr, "TEST_CHAT_ID must be numeric")
		os.Exit(2)
	}
	return id
}

func main() {
	c := newClient()
	chat := chatID()

	fmt.Println("ZevoGram Bot API check:", c.base)
	c.check("bot", "getMe", nil, 0)
	c.check("commands", "getMyCommands", nil, 0)
	c.check("webhook", "getWebhookInfo", nil, 0)
	c.check("menu", "getChatMenuButton", nil, 0)
	c.check("gifts", "getAvailableGifts", nil, 0)
	c.check("updates", "getUpdates", map[string]any{"timeout": 0}, 0)

	c.check("setCommands", "setMyCommands", map[string]any{
		"commands": []map[string]string{{"command": "zevo", "description": "ZevoGram Bot API check"}},
	}, 0)
	c.check("getCommands", "getMyCommands", nil, 0)
	c.check("deleteCommands", "deleteMyCommands", nil, 0)

	sent := c.check("sendMessage", "sendMessage", map[string]any{
		"chat_id": chat,
		"text":    "ZevoGram Bot API check",
	}, 0)
	var message struct {
		MessageID int `json:"message_id"`
	}
	if len(sent.Result) > 0 {
		_ = json.Unmarshal(sent.Result, &message)
	}
	if message.MessageID != 0 {
		c.check("editMessage", "editMessageText", map[string]any{
			"chat_id": chat, "message_id": message.MessageID, "text": "ZevoGram Bot API check (edited)",
		}, 0)
		c.check("chatAction", "sendChatAction", map[string]any{
			"chat_id": chat, "action": "typing",
		}, 0)
		c.check("deleteMessage", "deleteMessage", map[string]any{
			"chat_id": chat, "message_id": message.MessageID,
		}, 0)
	} else {
		c.failed = true
		fmt.Println("FAIL     editMessage         no message_id from sendMessage")
	}

	var gifts struct {
		Gifts []struct {
			Sticker struct {
				FileID string `json:"file_id"`
			} `json:"sticker"`
		} `json:"gifts"`
	}
	available := c.call("getAvailableGifts", nil)
	if len(available.Result) > 0 {
		_ = json.Unmarshal(available.Result, &gifts)
	}
	if len(gifts.Gifts) > 0 && gifts.Gifts[0].Sticker.FileID != "" {
		c.check("getFile", "getFile", map[string]any{
			"file_id": gifts.Gifts[0].Sticker.FileID,
		}, 0)
	}

	bad := &client{base: c.base, token: "invalid:invalid", http: c.http}
	bad.check("invalidToken", "getMe", nil, 401)

	if c.failed {
		fmt.Println("RESULT: FAIL")
		os.Exit(1)
	}
	fmt.Println("RESULT: OK")
}
