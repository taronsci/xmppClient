package xmpp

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

// // FromTo used to specify sender and receiver JIDs
// type FromTo struct {
// 	From jid.JID
// 	To   jid.JID
// }

func SendMessage(sess *xmpp.Session, recipient string, text string) error {
	ctx := context.Background()

	to, err := jid.Parse(recipient)
	if err != nil {
		fmt.Println("Invalid Recepient")
	}

	// if options == nil {
	// 	options = &FromTo{From: sess.LocalAddr(), To: sess.LocalAddr()}
	// } else {
	// 	if options.From.Domainpart() == "" {
	// 		options.From = sess.LocalAddr()
	// 	}
	// 	if options.To.Domainpart() == "" {
	// 		options.To = sess.LocalAddr()
	// 	}
	// }

	// <body>
	body := MessageBody{
		Text: text,
	}
	xmlData, err := xml.Marshal(body)
	r := strings.NewReader(string(xmlData))
	decoder := xml.NewDecoder(r)

	//wrap and send
	message := stanza.Message{
		To:   to,
		From: sess.LocalAddr(),
		Type: stanza.ChatMessage,
	}

	err = sess.Send(ctx, message.Wrap(decoder))
	if err != nil {
		fmt.Printf("error sending message: %v", err)
	}

	return nil
}
