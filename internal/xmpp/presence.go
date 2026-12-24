package xmpp

import (
	"context"
	"encoding/xml"
	"fmt"
	"strings"

	"mellium.im/xmlstream"
	"mellium.im/xmpp"
	"mellium.im/xmpp/stanza"
)

// PresenceBodyShow <show>away</show>
type PresenceBodyShow struct {
	XMLName xml.Name            `xml:"show"`
	Show    stanza.PresenceType `xml:",omitempty"`
}

// PresenceBodyStatus <status>Making coffee</status>
type PresenceBodyStatus struct {
	XMLName xml.Name `xml:"status"`
	Content string   `xml:",omitempty"`
}

func presenceOnline(sess *xmpp.Session) error {
	ctx := context.Background()

	// <show>
	show := PresenceBodyShow{
		Show: stanza.AvailablePresence,
	}
	xmlData, err := xml.Marshal(show)
	r1 := strings.NewReader(string(xmlData))
	decoder1 := xml.NewDecoder(r1)

	// <status>
	status := PresenceBodyStatus{
		Content: "Ready to talk",
	}
	xmlData, err = xml.Marshal(status)
	r2 := strings.NewReader(string(xmlData))
	decoder2 := xml.NewDecoder(r2)

	//combine
	payload := xmlstream.MultiReader(decoder1, decoder2)

	presence := stanza.Presence{
		Type: stanza.AvailablePresence,
	}
	err = sess.Send(ctx, presence.Wrap(payload))
	if err != nil {
		return fmt.Errorf("error sending online presence: %w", err)
	}

	return nil
}

func presenceOffline(sess *xmpp.Session) error {
	ctx := context.Background()

	// <show>
	show := PresenceBodyShow{
		Show: stanza.UnavailablePresence,
	}
	xmlData, err := xml.Marshal(show)
	r1 := strings.NewReader(string(xmlData))
	decoder1 := xml.NewDecoder(r1)

	// <status>
	status := PresenceBodyStatus{
		Content: "Offline",
	}
	xmlData, err = xml.Marshal(status)
	r2 := strings.NewReader(string(xmlData))
	decoder2 := xml.NewDecoder(r2)

	//combine to 1 tokenReader
	payload := xmlstream.MultiReader(decoder1, decoder2)

	//wrap and send
	var presence stanza.Presence
	err = sess.Send(ctx, presence.Wrap(payload))
	if err != nil {
		return fmt.Errorf("error sending offline presence: %w", err)
	}

	return nil
}
