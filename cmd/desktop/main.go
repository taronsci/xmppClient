package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"xmppClient/internal/app"
)

func main() {
	application := app.App{}
	err := application.Connect("config/client.json")
	if err != nil {
		log.Fatal("Error loading config:", err)
	}

	recipient := "տարոն@ծոց.հայ"

	// 	err = application.SendLocation(recipient)
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	//
	// 	err = application.DiscoInfo()
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	//
	// 	err = application.DiscoItems()
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	//
	// 	err = application.Ping()
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	//
	// 	err = application.GetRoster()
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}

	err = application.SendMessage(recipient, "ehlo!")
	if err != nil {
		log.Fatal(err)
	}

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	<-c // wait for Ctrl+C
	err = application.Disconnect()
	// err = xmpp.Disconnect(client.Session)
	if err != nil {
		fmt.Println("Disconnect error:", err)
	}
	fmt.Println("Exited cleanly")
	//select {}
}
