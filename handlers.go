package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"log"

	"mellium.im/xmlstream"
	"mellium.im/xmpp"
	"mellium.im/xmpp/stanza"
)

func handleServerResponses(sess *xmpp.Session) {
	handler := func(r xmlstream.TokenReadEncoder, start *xml.StartElement) error {
		return handleStanza(sess, r, start)
	}

	err := sess.Serve(xmpp.HandlerFunc(handler))
	if err != nil {
		log.Println(err)
	}
}

func handleStanza(session *xmpp.Session, r xmlstream.TokenReadEncoder, start *xml.StartElement) error {
	switch start.Name.Local {
	case "message":
		return handleMessage(session, r, start)
	case "presence":
		return handlePresence(session, r, start)
	case "iq":
		return handleIQ(session, r, start)
	}
	return nil
}

func handleIQ(sess *xmpp.Session, r xmlstream.TokenReadEncoder, start *xml.StartElement) error {
	fmt.Printf("Received %s: ", start.Name.Local)

	// get <iq>
	var p stanza.IQ
	msg := xmlstream.Token(start)
	err := xml.NewTokenDecoder(msg).DecodeElement(&p, start)
	if err != nil {
		if err != io.EOF {
			fmt.Println("error decoding inner part\n", err)
		}
	}
	fmt.Printf(" Type=%s, From=%s, ID=%s\n", p.Type, p.From, p.ID)

	// get
	dec := xml.NewTokenDecoder(r)
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		fmt.Println("Token:", tok)

		switch se := tok.(type) {
		case xml.StartElement:
			if se.Name.Local == "query" && se.Name.Space == "http://jabber.org/protocol/disco#info" {
				var query IqQueryDiscoInfo
				err := dec.DecodeElement(&query, &se)
				if err != nil {
					panic(err)
				}
				fmt.Printf("   category=%s type=%s name=%s\n", query.Identity.Category, query.Identity.Type, query.Identity.Name)
				printFeatures(query.Features)
				printX(query.X)
			}
			if se.Name.Local == "query" && se.Name.Space == "http://jabber.org/protocol/disco#items" {
				var query IqQueryDiscoItems
				err := dec.DecodeElement(&query, &se)
				if err != nil {
					panic(err)
				}
				printItems(query.Items)
			}

		}
	}

	return nil
}

func handlePresence(sess *xmpp.Session, r xmlstream.TokenReadEncoder, start *xml.StartElement) error {
	fmt.Printf("Received %s: ", start.Name.Local)

	// get <presence>
	var p stanza.Presence
	msg := xmlstream.Token(start)
	err := xml.NewTokenDecoder(msg).DecodeElement(&p, start)
	if err != nil {
		if err != io.EOF {
			fmt.Println("error decoding inner part\n", err)
		}
	}
	fmt.Printf(" From=%s, ID=%s\n", p.From, p.ID)

	// get <show> and <status>
	dec := xml.NewTokenDecoder(r)
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}

		switch se := tok.(type) {
		case xml.StartElement:
			if se.Name.Local == "show" {
				var show PresenceBodyShow
				err := dec.DecodeElement(&show, &se)
				if err != nil {
					panic(err)
				}
				fmt.Printf("   Show=%+v\n", show.Show)
			}
			if se.Name.Local == "status" {
				var status PresenceBodyStatus
				err = dec.DecodeElement(&status, &se)
				if err != nil {
					panic(err)
				}
				fmt.Printf("   Status=%+v\n", status.Content)
			}
		}
	}

	return nil
}

func handleMessage(sess *xmpp.Session, r xmlstream.TokenReadEncoder, start *xml.StartElement) error {
	fmt.Printf("Received %s: ", start.Name.Local)

	// get <message>
	var outer stanza.Message
	msg := xmlstream.Token(start)
	err := xml.NewTokenDecoder(msg).DecodeElement(&outer, start)
	if err != nil {
		if err != io.EOF {
			fmt.Println("error decoding message:", err)
		}
	}
	fmt.Printf("From:%s To:%s Type:%s ID:%s\n", outer.From, outer.To, outer.Type, outer.ID)

	// get things inside <message> eg. <body>, <stanza-id>
	dec := xml.NewTokenDecoder(r)
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		//fmt.Println("Token:", tok)
		//XEP-0080

		switch se := tok.(type) {
		case xml.StartElement:
			if se.Name.Local == "body" && se.Name.Space == "jabber:client" {
				var body MessageBody
				err := dec.DecodeElement(&body, &se)
				if err != nil {
					panic(err)
				}
				fmt.Printf("   %+v\n", body.Text)
			}
			if se.Name.Local == "stanza-id" && se.Name.Space == "urn:xmpp:sid:0" {
				var stanzaID stanza.ID
				err = dec.DecodeElement(&stanzaID, &se)
				if err != nil {
					panic(err)
				}
				fmt.Printf("   Stanza ID=%+v\n", stanzaID.ID) //XEP-0359 ?
			}
		}
	}

	return nil
}
