package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"slices"
	"strings"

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
	logFatalIfEmpty( envs["BITTORRENT_PASSWORD"], "BITTORRENT_PASSWORD")

	appConfig := AppConfig{
		QBittorentUrl:      envs["BITTORRENT_URL"],
		QBittorentPort:     envs["BITTORRENT_PORT"],
		QBittorentUsername: envs["BITTORRENT_USERNAME"],
		QBittorentPassword: envs["BITTORRENT_PASSWORD"],
		BotToken:           envs["BOT_TOKEN"],
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	opts := []bot.Option{
		bot.WithDefaultHandler(func(ctx context.Context, bot *bot.Bot, update *models.Update) {
			handler(ctx, bot, update, appConfig)
		}),
	}

	b, err := bot.New(appConfig.BotToken, opts...)
	if err != nil {
		panic(err)
	}

	fmt.Println("Bot Started...")
	b.Start(ctx)

}

func logFatalIfEmpty(value,identifier string, ) {
	if value == "" {
		log.Fatal("%s config is required", identifier)
	}
}

//FIX: it shouldn't have to authenticate every time, should store cookie and check if it's still valid
func handler(ctx context.Context, b *bot.Bot, update *models.Update, config AppConfig) {
	message := update.Message.Text
	//TODO consider a map of commands to functions instead of a switch statement
	switch message {

	case "/torrents":
		fmt.Println("Check bittorent")
		//TODO authenticate with bittorent
		client := &http.Client{}
		data := url.Values{}
		data.Set("username", config.QBittorentUsername)
		data.Set("password", config.QBittorentPassword)
		req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s:%s/api/v2/auth/login", config.QBittorentUrl, config.QBittorentPort), strings.NewReader(data.Encode()))
		if err != nil {
			log.Fatal(err)
		}

		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		res, err := client.Do(req)
		if err != nil {
			log.Fatal(err)
		}

		defer res.Body.Close()
		cookie := strings.Split(res.Header.Get("set-cookie"), ";")[0]

		//Also check status
		if cookie == "" {
			log.Fatal("Failed to authenticate with qBittorrent")
		}

		//Get torrents
		req, err = http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s:%s/api/v2/torrents/info", config.QBittorentUrl, config.QBittorentPort), nil)
		if err != nil {
			log.Fatal(err)
		}
		req.Header.Set("Cookie", cookie)
		res, err = client.Do(req)
		if err != nil {
			log.Fatal(err)
		}

		defer res.Body.Close()

		body, err := io.ReadAll(res.Body)
		if err != nil {
			log.Fatal(err)
		}

		var torrents []TorrentInfo
		err = json.Unmarshal(body, &torrents)
		if err != nil {
			log.Fatal(err)
		}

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
