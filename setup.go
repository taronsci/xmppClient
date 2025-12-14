package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"mellium.im/sasl"
	"mellium.im/xmpp"
	"mellium.im/xmpp/jid"
)

// Client data read from json file
type Client struct {
	JID      string `json:"username"` // տարոն@ծոց.հայ
	Password string `json:"password"`
}

func LoadClientConfig(path string) (*Client, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var client Client
	if err := json.Unmarshal(data, &client); err != nil {
		return nil, err
	}

	return &client, nil
}

func connect(c *Client) (*xmpp.Session, error) {
	j, err := jid.Parse(c.JID)
	if err != nil {
		return nil, fmt.Errorf("error parsing JID: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	features := []xmpp.StreamFeature{
		xmpp.StartTLS(
			&tls.Config{
				ServerName:         j.Domainpart(),
				InsecureSkipVerify: true,
			},
		),
		xmpp.BindResource(),
		xmpp.SASL(j.Localpart(), c.Password, sasl.ScramSha1Plus, sasl.ScramSha1, sasl.Plain),
	}

	sess, err := xmpp.DialClientSession(ctx, j, features...)
	if err != nil {
		return nil, fmt.Errorf("error creating XMPP session: %w", err)
	}

	fmt.Printf("Connected to XMPP server: %s", j.Domainpart())

	fmt.Println("Broadcasting online presence!")
	presenceErr := presenceOnline(sess)
	if presenceErr != nil {
		fmt.Println("error broadcasting online presence: %w", presenceErr)
	}

	go handleServerResponses(sess)

	return sess, nil
}

func disconnect(sess *xmpp.Session) error {
	if sess == nil {
		return nil
	}

	presenceErr := presenceOffline(sess)
	err := sess.Close()

	switch {
	case presenceErr != nil && err != nil:
		return fmt.Errorf("error broadcasting offline presence: %v failed disconnecting from XMPP server: %v", presenceErr, err)
	case presenceErr != nil:
		fmt.Println("Disconnected from XMPP server!")
		return presenceErr
	default:
		return err
	}
}
