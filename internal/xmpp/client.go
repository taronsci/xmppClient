package xmpp

import "C"
import (
	"context"
	"crypto/tls"
	"fmt"
	"time"

	"mellium.im/sasl"
	"mellium.im/xmpp"
	"mellium.im/xmpp/jid"
)

// Credentials read from json file
type Credentials struct {
	JID      string `json:"username"` // տարոն@ծոց.հայ
	Password string `json:"password"`
}

type Client struct {
	Session *xmpp.Session
	Me      jid.JID
}

func Connect(c *Credentials) (*Client, error) {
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

	fmt.Printf("Connected to XMPP server: %s\n", j.Domainpart())

	fmt.Println("Broadcasting online presence!")
	presenceErr := presenceOnline(sess)
	if presenceErr != nil {
		fmt.Println("error broadcasting online presence: %w", presenceErr)
	}

	go handleServerResponses(sess)

	client := Client{
		Session: sess,
		Me:      j,
	}

	return &client, nil
}

func Disconnect(sess *xmpp.Session) error {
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
