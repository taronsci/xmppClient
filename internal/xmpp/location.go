// gpsd, pubsub not tested
package xmpp

import (
	"bufio"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"

	"mellium.im/xmpp"
	"mellium.im/xmpp/stanza"

	"context"
)

type PubSub struct {
	XMLName   xml.Name   `xml:"pubsub"`
	Xmlns     string     `xml:"xmlns,attr"`
	Create    *Create    `xml:",omitempty"`
	Subscribe *Subscribe `xml:",omitempty"`
	Publish   *Publish   `xml:",omitempty"`
}

type Create struct {
	Node string `xml:"create>node,attr"`
}

// Subscribe to a node
type Subscribe struct {
	Node string `xml:"subscribe>node,attr"`
	JID  string `xml:"subscribe>jid,attr"`
}

// Publish to a node
type Publish struct {
	Node string `xml:"publish>node,attr"`
	Item *Item  `xml:"publish>item,omitempty"`
}

// Item to publish
type Item struct {
	ID     string  `xml:"id,attr"`
	Geoloc *Geoloc `xml:"geoloc,omitempty"`
}

// Geoloc coordinates
type Geoloc struct {
	XMLName   xml.Name `xml:"geoloc"`
	Xmlns     string   `xml:"xmlns,attr"`
	Lat       float64  `xml:"lat"`
	Lon       float64  `xml:"lon"`
	Alt       float64  `xml:"alt,omitempty"`
	Accuracy  float64  `xml:"accuracy,omitempty"`
	Timestamp string   `xml:"timestamp,omitempty"`
}

// TPV struct for gpsd
type TPV struct {
	Class     string  `json:"class"`
	Mode      int     `json:"mode"`
	Lat       float64 `json:"lat,omitempty"`
	Lon       float64 `json:"lon,omitempty"`
	Alt       float64 `json:"alt,omitempty"`
	Speed     float64 `json:"speed,omitempty"`
	Climb     float64 `json:"climb,omitempty"`
	Timestamp string  `json:"time,omitempty"`
}

// Location for getting Mac location (using objC via python or C)
type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Accuracy  float64 `json:"accuracy"`
	Timestamp float64 `json:"timestamp"`
}

var PythonAppPath = "xmpplocation/XmppLocation.app"
var PythonLogPath = "xmpplocation/XmppLocation.app/Contents/Resources/app.log"

var CAppPath = "xmpplocation/CLocationApp.app"
var CLogPath = "xmpplocation/CLocationApp.app/Contents/Resources/app.log"

func SendMyLocation(sess *xmpp.Session, recipient string) error {
	l, err := getLocationFromApp(CAppPath, CLogPath)
	if err != nil {
		return err
	}

	t := time.Unix(0, int64(l.Timestamp*1e9))
	fmt.Printf("Current location is: lat=%f, lon=%f, acc=%f, time=%s\n", l.Latitude, l.Longitude, l.Accuracy, t)

	location := fmt.Sprintf("geo:%f,%f", l.Latitude, l.Longitude)
	err = SendMessage(sess, recipient, location)
	if err != nil {
		return err
	}

	return nil
}

func getLocationFromApp(appPath string, logPath string) (*Location, error) {
	cmd := exec.Command("open", appPath)
	err := cmd.Run()
	if err != nil {
		fmt.Printf("Error launching app: %s err: %s", appPath, err)
	}

	var loc Location
	timeout := time.After(5 * time.Second)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			return nil, fmt.Errorf("timeout waiting for location JSON")
		case <-ticker.C:
			data, err := os.ReadFile(logPath)
			if err != nil {
				if !os.IsNotExist(err) {
					return nil, fmt.Errorf("error reading log file: %w", err)
				}
				continue
			}

			if err := json.Unmarshal(data, &loc); err == nil {
				return &loc, nil
			}
		}
	}
}

// NOT TESTED
func sendLocationPubSub(sess *xmpp.Session) {
	ctx := context.Background()

	//var loc Location
	loc, err := getLocationFromApp(PythonAppPath, PythonLogPath)
	if err != nil {
		fmt.Println(err)
	}

	pub := PubSub{
		Xmlns: "http://jabber.org/protocol/pubsub",
		Publish: &Publish{
			Node: "http://jabber.org/protocol/geoloc",
			Item: &Item{
				ID: "current",
				Geoloc: &Geoloc{
					Xmlns:    "http://jabber.org/protocol/geoloc",
					Lat:      loc.Latitude,
					Lon:      loc.Longitude,
					Accuracy: loc.Accuracy,
				},
			},
		},
	}

	xmlData, err := xml.Marshal(pub)
	r := strings.NewReader(string(xmlData))
	decoder := xml.NewDecoder(r)

	//wrap and send
	iq := stanza.IQ{
		Type: stanza.SetIQ,
		ID:   newIqId("loc"),
		To:   sess.RemoteAddr(),
	}
	err = sess.Send(ctx, iq.Wrap(decoder))
	if err != nil {
		fmt.Printf("error sending location iq: %v", err)
	}
}

// NOT TESTED
func getLocationGpsd() {
	conn, err := net.Dial("tcp", "localhost:2947")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// Tell GPSD we want JSON data
	fmt.Fprintf(conn, "?WATCH={\"enable\":true,\"json\":true};\n")

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := scanner.Text()
		var tpv TPV
		if err := json.Unmarshal([]byte(line), &tpv); err != nil {
			continue // ignore non-TPV messages
		}
		if tpv.Class == "TPV" && tpv.Mode >= 2 {
			fmt.Printf("Latitude: %f, Longitude: %f, Altitude: %f m\n", tpv.Lat, tpv.Lon, tpv.Alt)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
