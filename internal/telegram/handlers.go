package telegram

import (
	"context"
	"math"
	"meme-bot/internal/database"
	"meme-bot/internal/domain"
	"sort"
	"strconv"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func groupHandler(ctx context.Context, b *bot.Bot, _ *models.Update) {
	prevGroup, prevIsPhoto := domain.OpenGroup()

	if len(prevGroup) > 0 {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: cfg.AdminID,
			Text:   "🅿️ Prev group closed. New group opened",
		})
		err := database.InsertMeme(ctx, prevGroup, prevIsPhoto)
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

func closeGroupHandler(ctx context.Context, b *bot.Bot, _ *models.Update) {
	prevGroup, prevIsPhoto := domain.CloseGroup()

	if len(prevGroup) > 0 {
		err := database.InsertMeme(ctx, prevGroup, prevIsPhoto)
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

func showMemesHandler(ctx context.Context, b *bot.Bot, _ *models.Update) {
	//args := strings.Fields(u.Message.Text) args = args[1:]
	//initTime, err := strconv.ParseInt(args[0], 10, 64)
	//if err != nil {
	//	SendToAdmin(err.Error())
	//}

	memes, err := database.GetNotPostedMemes(ctx, 0, true)
	if err != nil {
		SendToAdmin(err.Error())
	}

	if len(memes) > 0 {
		for _, meme := range memes {
			SendMemeToAdmin(meme.FileIDs, meme.IsPhoto)
		}
	} else {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: cfg.AdminID,
			Text:   "No not posted memes left",
		})
	}
}

func showMemesLeftCountHandler(ctx context.Context, b *bot.Bot, _ *models.Update) {
	count, err := database.GetNotPostedMemesCount(ctx)
	if err != nil {
		SendToAdmin(err.Error())
	}

	minDays := math.Floor(float64(count) / 14.0)
	maxDays := math.Floor(float64(count) / 5.0)

	SendToAdmin("Memes left: " + strconv.Itoa(count) + " (" + strconv.Itoa(int(minDays)) + "-" + strconv.Itoa(int(maxDays)) + " days)")
}

func handler(ctx context.Context, b *bot.Bot, update *models.Update) {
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
					err := database.InsertMeme(ctx, prevGroup, prevIsPhoto)
					if err != nil {
						_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
							ChatID: cfg.AdminID,
							Text:   err.Error(),
						})
					}
				}
			} else {
				err := database.InsertMeme(ctx, []string{fileID}, true)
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
					err := database.InsertMeme(ctx, prevGroup, prevIsPhoto)
					if err != nil {
						_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
							ChatID: cfg.AdminID,
							Text:   err.Error(),
						})
					}
				}
			} else {
				err := database.InsertMeme(ctx, []string{fileID}, false)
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
