package tgbot

import (
	"fmt"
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
			{prior},
		},
	}
}

func PaginationKeyboard(page int, totalPages int) models.InlineKeyboardMarkup {
	var buttons []models.InlineKeyboardButton

	if page > 1 {
		buttons = append(buttons, models.InlineKeyboardButton{
			Text:         "⏪ 1",
			CallbackData: "page_1",
		})
		buttons = append(buttons, models.InlineKeyboardButton{
			Text:         "◀️",
			CallbackData: fmt.Sprintf("page_%d", page-1),
		})
	} else {
		buttons = append(buttons, models.InlineKeyboardButton{
			Text:         "·",
			CallbackData: "no_op",
		})
		buttons = append(buttons, models.InlineKeyboardButton{
			Text:         "·",
			CallbackData: "no_op",
		})
	}

	buttons = append(buttons, models.InlineKeyboardButton{
		Text:         fmt.Sprintf("%d / %d", page, totalPages),
		CallbackData: "noop",
	})

	if page < totalPages {
		buttons = append(buttons, models.InlineKeyboardButton{
			Text:         "▶️",
			CallbackData: fmt.Sprintf("page_%d", page+1),
		})
		buttons = append(buttons, models.InlineKeyboardButton{
			Text:         fmt.Sprintf("%d ⏩", totalPages),
			CallbackData: fmt.Sprintf("page_%d", totalPages),
		})
	} else {
		buttons = append(buttons, models.InlineKeyboardButton{
			Text:         "·",
			CallbackData: "noop",
		})
		buttons = append(buttons, models.InlineKeyboardButton{
			Text:         "·",
			CallbackData: "noop",
		})
	}

	return models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{buttons},
	}
}
