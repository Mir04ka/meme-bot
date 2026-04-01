package tgbot

import (
	"log"
	"meme-bot/internal/domain"
	"strconv"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (tb *TelegramBot) PostMeme(meme *domain.Meme) error {
	var media []models.InputMedia

	if meme.IsPhoto {
		for _, fileID := range meme.FileIDs {
			item := &models.InputMediaPhoto{
				Media: fileID,
			}

			media = append(media, item)
		}
	} else {
		for _, fileID := range meme.FileIDs {
			item := &models.InputMediaVideo{
				Media: fileID,
			}

			media = append(media, item)
		}
	}

	_, err := tb.bot.SendMediaGroup(tb.ctx, &bot.SendMediaGroupParams{
		ChatID: cfg.ChannelID,
		Media:  media,
	})
	if err != nil {
		log.Printf("SendPhoto error: %s", err)
		return err
	}

	return nil
}

func (tb *TelegramBot) SendMemeToAdmin(meme domain.Meme) error {
	var media []models.InputMedia

	if meme.IsPhoto {
		for _, fileID := range meme.FileIDs {
			item := &models.InputMediaPhoto{
				Media: fileID,
			}

			media = append(media, item)
		}
	} else {
		for _, fileID := range meme.FileIDs {
			item := &models.InputMediaVideo{
				Media: fileID,
			}

			media = append(media, item)
		}
	}

	_, err := tb.bot.SendMediaGroup(tb.ctx, &bot.SendMediaGroupParams{
		ChatID: cfg.AdminID,
		Media:  media,
	})
	if err != nil {
		log.Printf("SendPhoto error: %s", err)
		return err
	}

	markup := MemeKeyboard(meme)

	_, err = tb.bot.SendMessage(tb.ctx, &bot.SendMessageParams{
		ChatID:      cfg.AdminID,
		Text:        strconv.Itoa(meme.ID),
		ReplyMarkup: markup,
	})
	if err != nil {
		log.Printf("SendKeyboard error: %s", err)
		return err
	}

	return nil
}

func (tb *TelegramBot) SendError(text string) error {
	_, err := tb.bot.SendMessage(tb.ctx, &bot.SendMessageParams{
		ChatID: cfg.AdminID,
		Text:   text,
	})
	return err
}
