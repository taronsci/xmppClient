package app

import (
	"encoding/json"
	"fmt"
	"os"
	"xmppClient/internal/xmpp"
)

type App struct {
	client *xmpp.Client
}

func (app *App) Connect(credentials_file_path string) error {
	fmt.Println("loading config")
	credentials, err := loadClientConfig(credentials_file_path)
	if err != nil {
		return fmt.Errorf("Failed to read credentials: %w", err)
	}

	fmt.Println("connecting...")

	client, err := xmpp.Connect(credentials)
	if err != nil {
		return fmt.Errorf("Failed to Connect: %w", err)
	}

	app.client = client

	fmt.Println("connected!!")
	return nil
}

func loadClientConfig(path string) (*xmpp.Credentials, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var client xmpp.Credentials
	if err := json.Unmarshal(data, &client); err != nil {
		return nil, err
	}

	return &client, nil
}

func (app *App) Disconnect() error {
	err := xmpp.Disconnect(app.client.Session)
	if err != nil {
		return fmt.Errorf("Failed to Disconnect: %w", err)
	}

	return nil
}

func (app *App) SendMessage(recipient string, text string) error {
	fmt.Println("Sending message")

	err := xmpp.SendMessage(app.client.Session, recipient, text)
	if err != nil {
		fmt.Printf("error sending message: %s", err)
	}

	fmt.Println("message sent")
	return nil
}

func (app *App) SendLocation(recipient string) error {
	fmt.Println("Sending current location using App!")

	err := xmpp.SendMyLocation(app.client.Session, recipient)
	if err != nil {
		fmt.Printf("error sending location: %s", err)
	}

	fmt.Println("Location sent!")
	return nil
}

func (app *App) DiscoInfo() error {
	fmt.Println("Requesting IQ disco info!")

	err := xmpp.RequestDiscoInfo(app.client.Session)
	if err != nil {
		fmt.Println("error requesting disco info: %w", err)
	}

	return nil
}

func (app *App) DiscoItems() error {
	fmt.Println("Requesting IQ disco items!")

	err := xmpp.RequestDiscoItems(app.client.Session)
	if err != nil {
		fmt.Println("error requesting disco items: %w", err)
	}

	return nil
}

func (app *App) Ping() error {
	fmt.Println("Pinging server!")

	err := xmpp.RequestPing(app.client.Session)
	if err != nil {
		fmt.Println("error pinging server: %w", err)
	}

	return nil
}

func (app *App) GetRoster() error {
	fmt.Println("Attempting to get roster")

	_, err := xmpp.GetRoster(app.client.Session)
	if err != nil {
		fmt.Println("error requesting roster: %w", err)
	}

	return nil
}
