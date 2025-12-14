package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"strings"

	"mellium.im/xmpp"
	"mellium.im/xmpp/jid"
	"mellium.im/xmpp/stanza"
)

// MessageBody <body>Hello!</body>
type MessageBody struct {
	XMLName xml.Name `xml:"jabber:client body"`
	Text    string   `xml:",chardata"`
}

// FromTo used to specify sender and receiver JIDs
type FromTo struct {
	From jid.JID
	To   jid.JID
}

func sendMessage(sess *xmpp.Session, options *FromTo, text string) error {
	ctx := context.Background()

	if options == nil {
		options = &FromTo{From: sess.LocalAddr(), To: sess.LocalAddr()}
	} else {
		if options.From.Domainpart() == "" {
			options.From = sess.LocalAddr()
		}
		if options.To.Domainpart() == "" {
			options.To = sess.LocalAddr()
		}
	}

	// <body>
	body := MessageBody{
		Text: text,
	}
	xmlData, err := xml.Marshal(body)
	r := strings.NewReader(string(xmlData))
	decoder := xml.NewDecoder(r)

	//wrap and send
	message := stanza.Message{
		To:   options.To,
		From: options.From,
		Type: stanza.ChatMessage,
	}
	err = sess.Send(ctx, message.Wrap(decoder))
	if err != nil {
		fmt.Printf("error sending message: %v", err)
	}

	return nil
}
