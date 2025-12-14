package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"strings"

	"mellium.im/xmpp"
	"mellium.im/xmpp/jid"
	roster2 "mellium.im/xmpp/roster"
	"mellium.im/xmpp/stanza"
)

var IQID int

func newIqId(iqType string) string {
	IQID++
	return fmt.Sprintf("%d-%s", IQID, iqType)
}

// IqQueryDiscoInfo <query xmlns="http://jabber.org/protocol/disco#info"/> to get features supported by an entity
type IqQueryDiscoInfo struct {
	XMLName  xml.Name       `xml:"http://jabber.org/protocol/disco#info query"`
	Identity Identity       `xml:"identity,omitempty"`
	Features []DiscoFeature `xml:"feature,omitempty"`
	X        DiscoX         `xml:"x,omitempty"`
}
type Identity struct {
	Category string `xml:"category,attr,omitempty"`
	Type     string `xml:"type,attr,omitempty"`
	Name     string `xml:"name,attr,omitempty"`
}
type DiscoFeature struct {
	Var string `xml:"var,attr,omitempty"`
}
type DiscoX struct {
	XMLName xml.Name     `xml:"jabber:x:data x"`
	Type    string       `xml:"type,attr"`
	Fields  []DiscoField `xml:"field"`
}
type DiscoField struct {
	Var    string   `xml:"var,attr"`
	Type   string   `xml:"type,attr,omitempty"`
	Values []string `xml:"value"`
}

// IqQueryDiscoItems <query xmlns="http://jabber.org/protocol/disco#items"/>
type IqQueryDiscoItems struct {
	XMLName xml.Name    `xml:"http://jabber.org/protocol/disco#items query"`
	Items   []DiscoItem `xml:"item"`
}
type DiscoItem struct {
	XMLName xml.Name `xml:"item"`
	JID     jid.JID  `xml:"jid,attr"`
	Name    string   `xml:"name,attr"`
}

// IqQueryPing <ping xmlns="urn:xmpp:ping"/>
type IqQueryPing struct {
	XMLName xml.Name `xml:"urn:xmpp:ping ping"`
}

//// IqQueryVCard <ping xmlns="vcard-temp"/>
//type IqQueryVCard struct {
//	XMLName xml.Name `xml:"vcard-temp vCard"`
//}

func getRoster(sess *xmpp.Session) ([]roster2.Item, error) {
	ctx := context.Background()

	iter := roster2.Fetch(ctx, sess)
	defer iter.Close()

	var items []roster2.Item
	for iter.Next() {
		items = append(items, iter.Item())
	}

	if err := iter.Err(); err != nil {
		return nil, fmt.Errorf("error fetching roster: %w", err)
	}

	fmt.Println("Printing roster")
	printRoster(items)

	return items, nil
}

func requestDiscoInfo(sess *xmpp.Session) error {
	ctx := context.Background()

	var query IqQueryDiscoInfo
	xmlData, err := xml.Marshal(query)
	r := strings.NewReader(string(xmlData))
	decoder := xml.NewDecoder(r)

	//wrap and send
	iq := stanza.IQ{
		Type: stanza.GetIQ,
		ID:   newIqId("di_in"),
		To:   sess.RemoteAddr(),
	}
	err = sess.Send(ctx, iq.Wrap(decoder))
	if err != nil {
		fmt.Printf("error sending disco info: %v", err)
	}

	return nil
}

func requestDiscoItems(sess *xmpp.Session) error {
	ctx := context.Background()

	// <body>
	var query IqQueryDiscoItems
	xmlData, err := xml.Marshal(query)
	r := strings.NewReader(string(xmlData))
	decoder := xml.NewDecoder(r)

	//wrap and send
	iq := stanza.IQ{
		Type: stanza.GetIQ,
		ID:   newIqId("di_it"),
		To:   sess.RemoteAddr(),
	}
	err = sess.Send(ctx, iq.Wrap(decoder))
	if err != nil {
		fmt.Printf("error sending disco items: %v", err)
	}

	return nil
}

func requestPing(sess *xmpp.Session) error {
	ctx := context.Background()

	// <body>
	var ping IqQueryPing
	xmlData, err := xml.Marshal(ping)
	r := strings.NewReader(string(xmlData))
	decoder := xml.NewDecoder(r)

	//wrap and send
	iq := stanza.IQ{
		Type: stanza.GetIQ,
		ID:   newIqId("ping"),
		To:   sess.RemoteAddr(),
	}
	err = sess.Send(ctx, iq.Wrap(decoder))
	if err != nil {
		fmt.Printf("error sending ping: %v", err)
	}

	return nil
}
