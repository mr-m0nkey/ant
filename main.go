package main

import "fmt"

import (
	"context"
	"os"
	"os/signal"
	"log"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Hello, world!")

	if err := godotenv.Load(".env"); err != nil {
        log.Fatal(err)
    }

	envs, err := godotenv.Read(".env")
    if err != nil {
        log.Fatal(err)
    }

	telegramToken := envs["BOT_TOKEN"]

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	opts := []bot.Option{
		bot.WithDefaultHandler(handler),
	}

	b, err := bot.New(telegramToken, opts...)
	if err != nil {
		panic(err)
	}

	fmt.Println("Bot Started...")
	b.Start(ctx)
	

}


func handler(ctx context.Context, b *bot.Bot, update *models.Update) {
	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   update.Message.Text,
	})
}