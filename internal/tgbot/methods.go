package tgbot

import (
	"log"
	"meme-bot/internal/domain"
	"strconv"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (tb *TelegramBot) PostMeme(meme *domain.Meme) error {
	if len(meme.FileIDs) == 0 {
		return nil
	}

	if len(meme.FileIDs) == 1 {
		fileID := meme.FileIDs[0]
		if meme.IsPhoto {
			_, err := tb.bot.SendPhoto(tb.ctx, &bot.SendPhotoParams{
				ChatID: cfg.ChannelID,
				Photo:  &models.InputFileString{Data: fileID},
			})
			return err
		}

		_, err := tb.bot.SendVideo(tb.ctx, &bot.SendVideoParams{
			ChatID: cfg.ChannelID,
			Video:  &models.InputFileString{Data: fileID},
		})
		return err
	}

	var media []models.InputMedia

	if meme.IsPhoto {
		for _, fileID := range meme.FileIDs {
			media = append(media, &models.InputMediaPhoto{Media: fileID})
		}
	} else {
		for _, fileID := range meme.FileIDs {
			media = append(media, &models.InputMediaVideo{Media: fileID})
		}
	}

	_, err := tb.bot.SendMediaGroup(tb.ctx, &bot.SendMediaGroupParams{
		ChatID: cfg.ChannelID,
		Media:  media,
	})
	return err
}

func (tb *TelegramBot) SendMemeToAdmin(meme domain.Meme) error {
	if len(meme.FileIDs) == 0 {
		return nil
	}

	if len(meme.FileIDs) == 1 {
		fileID := meme.FileIDs[0]
		if meme.IsPhoto {
			_, err := tb.bot.SendPhoto(tb.ctx, &bot.SendPhotoParams{
				ChatID: cfg.AdminID,
				Photo:  &models.InputFileString{Data: fileID},
			})
			if err != nil {
				return err
			}
		} else {
			_, err := tb.bot.SendVideo(tb.ctx, &bot.SendVideoParams{
				ChatID: cfg.AdminID,
				Video:  &models.InputFileString{Data: fileID},
			})
			if err != nil {
				return err
			}
		}
	} else {
		var media []models.InputMedia
		if meme.IsPhoto {
			for _, fileID := range meme.FileIDs {
				media = append(media, &models.InputMediaPhoto{Media: fileID})
			}
		} else {
			for _, fileID := range meme.FileIDs {
				media = append(media, &models.InputMediaVideo{Media: fileID})
			}
		}

		_, err := tb.bot.SendMediaGroup(tb.ctx, &bot.SendMediaGroupParams{
			ChatID: cfg.AdminID,
			Media:  media,
		})
		if err != nil {
			return err
		}
	}

	markup := MemeKeyboard(meme)
	_, err := tb.bot.SendMessage(tb.ctx, &bot.SendMessageParams{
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
