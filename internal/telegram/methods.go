package telegram

import (
	"log"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func SendMeme(fileIDs []string, isPhoto bool) {
	var media []models.InputMedia

	if isPhoto {
		for _, fileID := range fileIDs {
			item := &models.InputMediaPhoto{
				Media: fileID,
			}

			media = append(media, item)
		}
	} else {
		for _, fileID := range fileIDs {
			item := &models.InputMediaVideo{
				Media: fileID,
			}

			media = append(media, item)
		}
	}

	_, err := mb.bot.SendMediaGroup(mb.ctx, &bot.SendMediaGroupParams{
		ChatID: cfg.ChannelID,
		Media:  media,
	})
	if err != nil {
		SendToAdmin(err.Error())
		log.Printf("SendPhoto error: %s", err)
		return
	}
}

func SendMemeToAdmin(fileIDs []string, isPhoto bool) {
	var media []models.InputMedia

	if isPhoto {
		for _, fileID := range fileIDs {
			item := &models.InputMediaPhoto{
				Media: fileID,
			}

			media = append(media, item)
		}
	} else {
		for _, fileID := range fileIDs {
			item := &models.InputMediaVideo{
				Media: fileID,
			}

			media = append(media, item)
		}
	}

	_, err := mb.bot.SendMediaGroup(mb.ctx, &bot.SendMediaGroupParams{
		ChatID: cfg.AdminID,
		Media:  media,
	})
	if err != nil {
		log.Printf("SendPhoto error: %s", err)
		return
	}
}

func SendToAdmin(text string) {
	_, _ = mb.bot.SendMessage(mb.ctx, &bot.SendMessageParams{
		ChatID: cfg.AdminID,
		Text:   text,
	})
}
