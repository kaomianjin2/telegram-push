package telegram_push

import (
	"io/ioutil"
	"testing"
)

func TestPush(t *testing.T) {
	bot, err := NewBot("6292971299:AAGtJ-hiU8Vv5tES5qzpOTFcfGCJiIvcC1y", 5059538011)
	if err != nil {
		t.Fatal(err)
		return
	}

	err = bot.SendText("👍")
	if err != nil {
		return
	}
	f, err := ioutil.ReadFile("./pic.jpg")
	if err != nil {
		t.Fatal(err)
		return
	}
	err = bot.SendImage(f)
	if err != nil {
		return
	}
}
