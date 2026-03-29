package tgbot

import (
	"context"
	"math"
	"meme-bot/internal/domain"
	"sort"
	"strconv"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (tb *TelegramBot) groupHandler(ctx context.Context, b *bot.Bot, _ *models.Update) {
	prevGroup, prevIsPhoto := domain.OpenGroup()

	if len(prevGroup) > 0 {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: cfg.AdminID,
			Text:   "🅿️ Prev group closed. New group opened",
		})
		memeInstance := domain.Meme{
			ID:          0,
			FileIDs:     prevGroup,
			IsPhoto:     prevIsPhoto,
			Prioritized: false,
		}
		err := tb.repo.Add(ctx, memeInstance)
		if err != nil {
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: cfg.AdminID,
				Text:   err.Error(),
			})
		}
	} else {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: cfg.AdminID,
			Text:   "✅ Group opened",
		})
	}
}

func (tb *TelegramBot) closeGroupHandler(ctx context.Context, b *bot.Bot, _ *models.Update) {
	prevGroup, prevIsPhoto := domain.CloseGroup()

	if len(prevGroup) > 0 {
		memeInstance := domain.Meme{
			ID:          0,
			FileIDs:     prevGroup,
			IsPhoto:     prevIsPhoto,
			Prioritized: false,
		}
		err := tb.repo.Add(ctx, memeInstance)
		if err != nil {
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: cfg.AdminID,
				Text:   err.Error(),
			})
		}
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: cfg.AdminID,
		Text:   "⚠️ Group closed",
	})
}

func (tb *TelegramBot) showMemesHandler(ctx context.Context, b *bot.Bot, _ *models.Update) {
	memes, err := tb.repo.GetNotPostedMemes(ctx, 0, true)
	if err != nil {
		_ = tb.SendError(err.Error())
	}

	if len(memes) > 0 {
		for _, meme := range memes {
			_ = tb.SendMemeToAdmin(meme)
		}
	} else {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: cfg.AdminID,
			Text:   "No not posted memes left",
		})
	}
}

func (tb *TelegramBot) showMemesLeftCountHandler(ctx context.Context, b *bot.Bot, _ *models.Update) {
	count, err := tb.repo.GetNotPostedMemesCount(ctx)
	if err != nil {
		_ = tb.SendError(err.Error())
	}

	days := math.Floor(float64(count) / 7.0)

	_ = tb.SendError("Memes left: " + strconv.Itoa(count) + " (" + strconv.Itoa(int(days)) + " days)")
}

func (tb *TelegramBot) handler(ctx context.Context, b *bot.Bot, update *models.Update) {
	msg := update.Message
	if msg == nil {
		return
	}

	if msg.From.ID == cfg.AdminID {
		if len(msg.Photo) > 0 {
			sort.Slice(msg.Photo, func(i, j int) bool {
				return msg.Photo[i].FileSize < msg.Photo[j].FileSize
			})
			fileID := msg.Photo[len(msg.Photo)-1].FileID

			if domain.IsGroupMode {
				prevGroup, prevIsPhoto := domain.AddToGroup(fileID, true)

				if len(prevGroup) > 0 {
					memeInstance := domain.Meme{
						ID:          0,
						FileIDs:     prevGroup,
						IsPhoto:     prevIsPhoto,
						Prioritized: false,
					}
					err := tb.repo.Add(ctx, memeInstance)
					if err != nil {
						_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
							ChatID: cfg.AdminID,
							Text:   err.Error(),
						})
					}
				}
			} else {
				memeInstance := domain.Meme{
					ID:          0,
					FileIDs:     []string{fileID},
					IsPhoto:     true,
					Prioritized: false,
				}
				err := tb.repo.Add(ctx, memeInstance)
				if err != nil {
					_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
						ChatID: cfg.AdminID,
						Text:   err.Error(),
					})
				}
			}
		}

		if msg.Video != nil {
			fileID := (*msg.Video).FileID

			if domain.IsGroupMode {
				prevGroup, prevIsPhoto := domain.AddToGroup(fileID, false)

				if len(prevGroup) > 0 {
					memeInstance := domain.Meme{
						ID:          0,
						FileIDs:     prevGroup,
						IsPhoto:     prevIsPhoto,
						Prioritized: false,
					}
					err := tb.repo.Add(ctx, memeInstance)
					if err != nil {
						_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
							ChatID: cfg.AdminID,
							Text:   err.Error(),
						})
					}
				}
			} else {
				memeInstance := domain.Meme{
					ID:          0,
					FileIDs:     []string{fileID},
					IsPhoto:     false,
					Prioritized: false,
				}
				err := tb.repo.Add(ctx, memeInstance)
				if err != nil {
					_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
						ChatID: cfg.AdminID,
						Text:   err.Error(),
					})
				}
			}
		}
	}
}
