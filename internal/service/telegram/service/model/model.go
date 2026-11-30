package model

import (
	"encoding/json"
	"time"

	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

// Rep — конверт любого ответа Bot API: {"ok":true,"result":…} или {"ok":false,"error_code":…,"description":…}.
type Rep struct {
	Ok          bool            `json:"ok"`
	Result      json.RawMessage `json:"result"`
	ErrorCode   int             `json:"error_code"`
	Description string          `json:"description"`
	Parameters  *RepParameters  `json:"parameters"`
}

type RepParameters struct {
	RetryAfter int `json:"retry_after"` // секунды (для 429)
}

// SendMessageReq — https://core.telegram.org/bots/api#sendmessage (без parse_mode: текст как есть,
// иначе «_» или «*» в имени сломали бы разметку).
type SendMessageReq struct {
	ChatId                int64                 `json:"chat_id"`
	Text                  string                `json:"text"`
	DisableWebPagePreview bool                  `json:"disable_web_page_preview,omitempty"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// InlineKeyboardMarkup — кнопки под сообщением, https://core.telegram.org/bots/api#inlinekeyboardmarkup
type InlineKeyboardMarkup struct {
	InlineKeyboard [][]InlineKeyboardButton `json:"inline_keyboard"`
}

type InlineKeyboardButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data"`
}

// EncodeButtons — кнопки в один ряд.
func EncodeButtons(buttons []tgModel.Button) *InlineKeyboardMarkup {
	row := make([]InlineKeyboardButton, 0, len(buttons))
	for _, b := range buttons {
		row = append(row, InlineKeyboardButton{Text: b.Text, CallbackData: b.Data})
	}
	return &InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{row}}
}

// MessageIdRep — из ответа sendMessage нужен только id сообщения.
type MessageIdRep struct {
	MessageId int64 `json:"message_id"`
}

// EditMessageTextReq — https://core.telegram.org/bots/api#editmessagetext. Без reply_markup → кнопки убираются.
type EditMessageTextReq struct {
	ChatId    int64  `json:"chat_id"`
	MessageId int64  `json:"message_id"`
	Text      string `json:"text"`
}

// AnswerCallbackQueryReq — https://core.telegram.org/bots/api#answercallbackquery (убирает «часики» на кнопке).
type AnswerCallbackQueryReq struct {
	CallbackQueryId string `json:"callback_query_id"`
	Text            string `json:"text,omitempty"`
}

// GetMeRep — https://core.telegram.org/bots/api#getme
type GetMeRep struct {
	Id       int64  `json:"id"`
	Username string `json:"username"`
}

// GetUpdatesReq — https://core.telegram.org/bots/api#getupdates. Просим только сообщения и нажатия кнопок.
type GetUpdatesReq struct {
	Offset         int64    `json:"offset,omitempty"`
	Timeout        int      `json:"timeout"` // секунды long polling
	AllowedUpdates []string `json:"allowed_updates"`
}

type UpdateRep struct {
	UpdateId      int64             `json:"update_id"`
	Message       *MessageRep       `json:"message"`
	CallbackQuery *CallbackQueryRep `json:"callback_query"`
}

type MessageRep struct {
	MessageId int64   `json:"message_id"`
	Date      int64   `json:"date"` // unix, секунды
	Chat      ChatRep `json:"chat"`
	Text      string  `json:"text"`
}

// CallbackQueryRep — https://core.telegram.org/bots/api#callbackquery
type CallbackQueryRep struct {
	Id      string      `json:"id"`
	From    UserRep     `json:"from"`
	Message *MessageRep `json:"message"`
	Data    string      `json:"data"`
}

type UserRep struct {
	Id int64 `json:"id"`
}

type ChatRep struct {
	Id   int64  `json:"id"`
	Type string `json:"type"`
}

func DecodeUpdate(v UpdateRep, _ int) tgModel.Update {
	u := tgModel.Update{Id: v.UpdateId}
	if v.Message != nil {
		u.ChatId = v.Message.Chat.Id
		u.ChatType = v.Message.Chat.Type
		u.Text = v.Message.Text
		u.Date = time.Unix(v.Message.Date, 0)
	}
	if c := v.CallbackQuery; c != nil {
		u.Callback = &tgModel.Callback{Id: c.Id, FromId: c.From.Id, Data: c.Data}
		if c.Message != nil {
			u.Callback.ChatId = c.Message.Chat.Id
			u.Callback.MessageId = c.Message.MessageId
		}
	}
	return u
}
