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

// SendText 发送文本(可包含emoji表情)
func (b *Bot) SendText(content string) error {
	msg := tgbotapi.NewMessage(b.chatID, content)
	return b.send(msg)
}

// SendImage 发送图片
//  @Description:
//  @receiver b
//  @param content 图片内容
//  @return error
//
func (b *Bot) SendImage(content []byte) error {
	photo := tgbotapi.NewPhoto(b.chatID, tgbotapi.FileBytes{
		Bytes: content,
	})
	return b.send(photo)
}

// SendVideo 发送视频
func (b *Bot) SendVideo(content []byte) error {
	video := tgbotapi.NewVideo(b.chatID, tgbotapi.FileBytes{
		Bytes: content,
	})
	return b.send(video)
}

// SendAudio 发送音频
func (b *Bot) SendAudio(content []byte) error {
	audio := tgbotapi.NewAudio(b.chatID, tgbotapi.FileBytes{
		Bytes: content,
	})
	return b.send(audio)
}

//  @Description: 发送图片和文本
//  @receiver b
//  @param content 图片 内容
//  @param caption 视频标题
//  @return tgbotapi.Message
//  @return error
//
func (b *Bot) SendImageAndText(content []byte, caption string) error {
	photo := tgbotapi.NewInputMediaPhoto(tgbotapi.FileBytes{
		Bytes: content,
	})
	photo.Caption = caption
	return b.sendMediaGroup(photo)
}

// SendVideoAndText 发送视频和文本
func (b *Bot) SendVideoAndText(content []byte, caption string) error {
	video := tgbotapi.NewInputMediaVideo(tgbotapi.FileBytes{
		Bytes: content,
	})
	video.Caption = caption
	return b.sendMediaGroup(video)
}

// SendAudioAndText 发送音频和文本
func (b *Bot) SendAudioAndText(content []byte, caption string) error {
	audio := tgbotapi.NewInputMediaAudio(tgbotapi.FileBytes{
		Bytes: content,
	})
	audio.Caption = caption
	return b.sendMediaGroup(audio)
}

func (b *Bot) send(c tgbotapi.Chattable) error {
	_, err := b.botAPI.Send(c)
	return err
}

func (b *Bot) sendMediaGroup(file interface{}) error {
	cfg := tgbotapi.NewMediaGroup(b.chatID, []interface{}{file})
	_, err := b.botAPI.SendMediaGroup(cfg)
	return err
}
