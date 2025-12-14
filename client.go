package main

import "C"
import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	client, err := LoadClientConfig("config/client.json")
	//client, err := LoadClientConfig("config/me.json")
	if err != nil {
		log.Fatal("Error loading config:", err)
	}
	sess, err := connect(client)
	if err != nil {
		log.Fatal(err)
	}
	defer sess.Close()

	//from, err := jid.Parse(client.JID)
	//if err != nil {
	//	log.Fatal(err)
	//}

	//to, err := jid.Parse(client.JID) //put a string as argument eg. "տարոն@ծոց.հայ"
	//if err != nil {
	//	log.Fatal(err)
	//}

	//fromTo := FromTo{
	//	From: from,
	//	To:   to, //you can send message to yourself
	//}

	//fmt.Println("Sending current location using App!")
	//err = sendMyLocation(sess, &fromTo)
	//if err != nil {
	//	log.Fatal(err)
	//}
	//fmt.Println("Location sent!")

	//fmt.Println("Requesting IQ disco info!")
	//discoInfErr := requestDiscoInfo(sess)
	//if discoInfErr != nil {
	//	fmt.Println("error requesting disco info: %w", discoInfErr)
	//}

	//fmt.Println("Requesting IQ disco items!")
	//discoItErr := requestDiscoItems(sess)
	//if discoItErr != nil {
	//	fmt.Println("error requesting disco items: %w", discoItErr)
	//}

	//fmt.Println("Pinging server!")
	//pingErr := requestPing(sess)
	//if pingErr != nil {
	//	fmt.Println("error pinging server: %w", pingErr)
	//}

	//fmt.Println("Attempting to get roster")
	//_, err = getRoster(sess)
	//if err != nil {
	//	log.Fatal(err)
	//}

	//fmt.Println("Sending message")
	//text := "ehlo!"
	//messageErr := sendMessage(sess, &fromTo, text)
	//if messageErr != nil {
	//	fmt.Printf("error sending message: %s", messageErr)
	//}
	//fmt.Println("message sent")

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	<-c // wait for Ctrl+C
	err = disconnect(sess)
	if err != nil {
		fmt.Println("Disconnect error:", err)
	}
	fmt.Println("Exited cleanly")
	//select {}
}
