package bittorent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	Url           string
	Port          string
	Username      string
	Password      string
	SessionCookie ClientCookie
}

type ClientCookie struct {
	cookie     string
	expiration time.Time
}

type TorrentInfo struct {
	Name           string `json:"name"`
	State          string `json:"state"`
	Num_complete   int64  `json:"num_complete"`
	Num_incomplete int64  `json:"num_incomplete"`
	Total_size     int64  `json:"total_size"`
	Size           int64  `json:"size"`
}

func (c *Client) authenticate(ctx context.Context) error {
	fmt.Println("Authenticating with qBittorrent...")
	client := &http.Client{}
	data := url.Values{}
	data.Set("username", c.Username)
	data.Set("password", c.Password)
	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s:%s/api/v2/auth/login", c.Url, c.Port), strings.NewReader(data.Encode()))
	if err != nil {
		log.Fatal(err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	res, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}

	defer res.Body.Close()
	//TODO make this more readable
	cookie := strings.Split(res.Header.Get("set-cookie"), ";")[0]
	expiresSection := strings.Split(res.Header.Get("set-cookie"), ";")[3]
	expiration := strings.Split(expiresSection, "=")[1]
	expiry, err := time.Parse("Mon, 02-Jan-2006 15:04:05 MST", expiration)
	expiry = time.Time.Add(expiry, -10*time.Minute)

	if err != nil {
		log.Fatal(err)
	}

	//Also check status
	if cookie == "" {
		log.Fatal("Failed to authenticate with qBittorrent")
	}

	c.SessionCookie = ClientCookie{
		cookie:     cookie,
		expiration: expiry,
	}
	return nil
}

func (c *Client) GetTorrents(ctx context.Context) []TorrentInfo {

	if c.SessionCookie == (ClientCookie{}) || time.Now().After(c.SessionCookie.expiration) {
		err := c.authenticate(ctx)
		if err != nil {
			log.Fatal(err)
		}
	}

	client := &http.Client{}

	//Get torrents
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s:%s/api/v2/torrents/info", c.Url, c.Port), nil)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Cookie", c.SessionCookie.cookie)
	res, err := client.Do(req)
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
	return torrents
}
