package main

import "github.com/mr-m0nkey/ant/internal/clients/bittorent"

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"slices"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/joho/godotenv"
)

// TODO extract full bittorent url
type AppConfig struct {
	QBittorentUrl      string
	QBittorentPort     string
	QBittorentUsername string
	QBittorentPassword string
	BotToken           string
}

type TorrentInfo struct {
	Name           string `json:"name"`
	State          string `json:"state"`
	Num_complete   int64  `json:"num_complete"`
	Num_incomplete int64  `json:"num_incomplete"`
	Total_size     int64  `json:"total_size"`
	Size           int64  `json:"size"`
}

func main() {
	fmt.Println("Hello, world!")

	if err := godotenv.Load(".env"); err != nil {
		log.Fatal(err)
	}

	envs, err := godotenv.Read(".env")
	if err != nil {
		log.Fatal(err)
	}

	//TODO improve this
	logFatalIfEmpty(envs["BOT_TOKEN"], "BOT_TOKEN")
	logFatalIfEmpty(envs["BITTORRENT_URL"], "BITTORRENT_URL")
	logFatalIfEmpty(envs["BITTORRENT_PORT"], "BITTORRENT_PORT")
	logFatalIfEmpty(envs["BITTORRENT_USERNAME"], "BITTORRENT_USERNAME")
	logFatalIfEmpty(envs["BITTORRENT_PASSWORD"], "BITTORRENT_PASSWORD")

	appConfig := AppConfig{
		QBittorentUrl:      envs["BITTORRENT_URL"],
		QBittorentPort:     envs["BITTORRENT_PORT"],
		QBittorentUsername: envs["BITTORRENT_USERNAME"],
		QBittorentPassword: envs["BITTORRENT_PASSWORD"],
		BotToken:           envs["BOT_TOKEN"],
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	bittorentClient := bittorent.Client{
		Url:      appConfig.QBittorentUrl,
		Port:     appConfig.QBittorentPort,
		Username: appConfig.QBittorentUsername,
		Password: appConfig.QBittorentPassword,
	}

	opts := []bot.Option{
		bot.WithDefaultHandler(func(ctx context.Context, bot *bot.Bot, update *models.Update) {
			handler(ctx, bot, update, appConfig, &bittorentClient)
		}),
	}

	b, err := bot.New(appConfig.BotToken, opts...)
	if err != nil {
		panic(err)
	}

	fmt.Println("Bot Started...")
	b.Start(ctx)

}

func logFatalIfEmpty(value, identifier string) {
	if value == "" {
		log.Fatal("%s config is required", identifier)
	}
}

// FIX: it shouldn't have to authenticate every time, should store cookie and check if it's still valid
// TODO: pass modt of the fields through a builder object
func handler(ctx context.Context, b *bot.Bot, update *models.Update, config AppConfig, bittorrentClient *bittorent.Client) {
	message := update.Message.Text
	//TODO consider a map of commands to functions instead of a switch statement
	switch message {

	case "/torrents":
		torrents := bittorrentClient.GetTorrents(ctx)

		var message string
		if len(torrents) == 0 {
			message = "No torrents found"
			return
		}

		for torrentChunk := range slices.Chunk(torrents, 5) {
			for torrent := range torrentChunk {
				message += fmt.Sprintf("Name: %s\nState: %s\n Progress: %d\n\n", torrents[torrent].Name, torrents[torrent].State, (torrents[torrent].Size/torrents[torrent].Total_size)*100)
			}

			b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: update.Message.Chat.ID,
				Text:   message,
			})

			message = ""
		}

		fmt.Println("Message sent")

	default:
		fmt.Println("Command not recognised")
		b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "Unrecognised command",
		})

	}

}
