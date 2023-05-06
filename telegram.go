package telegram_push

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

type Bot struct {
	botAPI *tgbotapi.BotAPI
	chatID int64 // 机器人的chatID
}

// NewBot 初始化机器人API
func NewBot(token string, chatID int64) (*Bot, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}
	return &Bot{
		botAPI: bot,
		chatID: chatID,
	}, nil
}

// SendText 发送文本(可包含表情)
func (b *Bot) SendText(content string) (tgbotapi.Message, error) {
	msg := tgbotapi.NewMessage(b.chatID, content)
	return b.botAPI.Send(msg)
}

// SendEmoji 发送表情
func (b *Bot) SendEmoji(content string) (tgbotapi.Message, error) {
	emoji := tgbotapi.NewDiceWithEmoji(b.chatID, content)
	return b.botAPI.Send(emoji)
}

// SendImage 发送图片
func (b *Bot) SendImage(content []byte, name string) (tgbotapi.Message, error) {
	photo := tgbotapi.NewPhoto(b.chatID, tgbotapi.FileBytes{
		Name:  name,
		Bytes: content,
	})
	return b.botAPI.Send(photo)
}

// SendVideo 发送视频
func (b *Bot) SendVideo(content []byte, name string) (tgbotapi.Message, error) {
	video := tgbotapi.NewVideo(b.chatID, tgbotapi.FileBytes{
		Name:  name,
		Bytes: content,
	})
	return b.botAPI.Send(video)
}

// SendAudio 发送音频
func (b *Bot) SendAudio(content []byte, name string) (tgbotapi.Message, error) {
	audio := tgbotapi.NewAudio(b.chatID, tgbotapi.FileBytes{
		Name:  name,
		Bytes: content,
	})
	return b.botAPI.Send(audio)
}
