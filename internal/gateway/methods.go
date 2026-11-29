// Package gateway implements the standalone ZevoGram Bot API service.
//
// The service is a separate Go process. It exposes the complete Bot API method
// surface and forwards calls to the canonical ZevoGram data source (the
// embedded gateway inside telesrv). The method registry below is the single
// source of truth for routing, validation and documentation.
package gateway

// Method describes one Bot API method exposed by the service.
type Method struct {
	Name        string
	Group       string
	Description string
	Disabled    bool
}

// Methods is the full dispatchable surface of the ZevoGram Bot API.
// answerShippingQuery is intentionally disabled by product design and returns
// HTTP 501 with METHOD_NOT_FOUND, matching the embedded gateway.
var Methods = []Method{
	{Name: "getMe", Group: "Bot", Description: "Basic information about the bot"},
	{Name: "setMyCommands", Group: "Bot", Description: "Set the bot command list"},
	{Name: "deleteMyCommands", Group: "Bot", Description: "Delete the bot command list"},
	{Name: "getMyCommands", Group: "Bot", Description: "Get the bot command list"},

	{Name: "getUpdates", Group: "Updates", Description: "Receive updates via long polling"},
	{Name: "dropPendingUpdates", Group: "Updates", Description: "Discard queued updates"},

	{Name: "sendMessage", Group: "Messages", Description: "Send a text message"},
	{Name: "sendRichMessage", Group: "Messages", Description: "Send a message with rich blocks"},
	{Name: "editMessageText", Group: "Messages", Description: "Edit message text"},
	{Name: "editMessageCaption", Group: "Messages", Description: "Edit media caption"},
	{Name: "editMessageReplyMarkup", Group: "Messages", Description: "Edit inline keyboard"},
	{Name: "deleteMessage", Group: "Messages", Description: "Delete a message"},
	{Name: "sendChatAction", Group: "Messages", Description: "Report a chat action"},

	{Name: "sendPhoto", Group: "Media", Description: "Send a photo"},
	{Name: "sendAnimation", Group: "Media", Description: "Send an animation"},
	{Name: "sendAudio", Group: "Media", Description: "Send audio"},
	{Name: "sendDocument", Group: "Media", Description: "Send a document"},
	{Name: "sendLivePhoto", Group: "Media", Description: "Send a live photo"},
	{Name: "sendSticker", Group: "Media", Description: "Send a sticker"},
	{Name: "sendVideo", Group: "Media", Description: "Send a video"},
	{Name: "sendVideoNote", Group: "Media", Description: "Send a video note"},
	{Name: "sendVoice", Group: "Media", Description: "Send a voice message"},
	{Name: "sendContact", Group: "Media", Description: "Send a contact"},
	{Name: "sendLocation", Group: "Media", Description: "Send a location"},
	{Name: "sendVenue", Group: "Media", Description: "Send a venue"},

	{Name: "editEphemeralMessageText", Group: "Ephemeral", Description: "Edit ephemeral text"},
	{Name: "editEphemeralMessageMedia", Group: "Ephemeral", Description: "Edit ephemeral media"},
	{Name: "editEphemeralMessageCaption", Group: "Ephemeral", Description: "Edit ephemeral caption"},
	{Name: "editEphemeralMessageReplyMarkup", Group: "Ephemeral", Description: "Edit ephemeral markup"},
	{Name: "deleteEphemeralMessage", Group: "Ephemeral", Description: "Delete an ephemeral message"},

	{Name: "answerCallbackQuery", Group: "Callbacks", Description: "Answer a callback query"},

	{Name: "getFile", Group: "Files", Description: "Resolve a file ID"},
	// GET /file/bot<TOKEN>/<file_path> is a route, not a method.
	{Name: "setWebhook", Group: "Webhooks", Description: "Configure a webhook"},
	{Name: "deleteWebhook", Group: "Webhooks", Description: "Remove the webhook"},
	{Name: "getWebhookInfo", Group: "Webhooks", Description: "Inspect webhook state"},

	{Name: "setChatMenuButton", Group: "Interface", Description: "Set the chat menu button"},
	{Name: "getChatMenuButton", Group: "Interface", Description: "Get the chat menu button"},
	{Name: "setUserEmojiStatus", Group: "Interface", Description: "Set a user emoji status"},

	{Name: "answerWebAppQuery", Group: "WebApps", Description: "Answer a Web App query"},
	{Name: "savePreparedInlineMessage", Group: "WebApps", Description: "Save a prepared inline message"},

	{Name: "getAvailableGifts", Group: "Gifts", Description: "List available gifts"},
	{Name: "sendGift", Group: "Gifts", Description: "Send a gift"},
	{Name: "giftPremiumSubscription", Group: "Premium", Description: "Gift Premium"},

	{Name: "sendInvoice", Group: "Payments", Description: "Create and send a Stars invoice"},
	{Name: "refundStarPayment", Group: "Payments", Description: "Refund a Stars payment"},
	{Name: "answerPreCheckoutQuery", Group: "Payments", Description: "Confirm a checkout"},
	{Name: "answerShippingQuery", Group: "Payments", Description: "Shipping queries are not supported", Disabled: true},
}

var methodSet = func() map[string]Method {
	out := make(map[string]Method, len(Methods))
	for _, m := range Methods {
		out[m.Name] = m
	}
	return out
}()

// Lookup returns a method by its case-insensitive name.
func Lookup(name string) (Method, bool) {
	m, ok := methodSet[name]
	return m, ok
}

// Groups returns method names grouped by their module, preserving order.
func Groups() map[string][]string {
	out := make(map[string][]string)
	for _, m := range Methods {
		out[m.Group] = append(out[m.Group], m.Name)
	}
	return out
}
