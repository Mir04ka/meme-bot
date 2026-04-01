package tgbot

import (
	"meme-bot/internal/domain"
	"strconv"

	"github.com/go-telegram/bot/models"
)

func MemeKeyboard(meme domain.Meme) models.InlineKeyboardMarkup {
	prior := models.InlineKeyboardButton{Text: " 🕐 ", CallbackData: "setPrioritized_" + strconv.Itoa(meme.ID)}
	if meme.Prioritized {
		prior = models.InlineKeyboardButton{Text: " ⚠️ ", CallbackData: "setUnprioritized_" + strconv.Itoa(meme.ID)}
	}

	return models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: "⏪", CallbackData: "btn1"},
				{Text: "◀️", CallbackData: "btn1"},
				prior,
				{Text: "▶️", CallbackData: "btn1"},
				{Text: "⏩", CallbackData: "btn1"},
			},
		},
	}
}
