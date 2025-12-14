package main

import (
	"fmt"

	roster2 "mellium.im/xmpp/roster"
)

// disco info
func printFeatures(features []DiscoFeature) {
	fmt.Println("Printing Features")
	if len(features) == 0 {
		fmt.Println("Features is empty :(")
	}
	for _, feature := range features {
		fmt.Printf("<feature var=%s/>\n", feature.Var)
	}
}

// disco info: XEP-0004
func printX(x DiscoX) {
	fmt.Println("Printing X")
	for _, field := range x.Fields {
		fmt.Printf("<field var=%s type=%s/>\n", field.Var, field.Type)
		for _, value := range field.Values {
			fmt.Printf("   Value: %s\n", value)
		}
	}
}

// disco items
func printItems(items []DiscoItem) {
	fmt.Println("Printing Items")
	if len(items) == 0 {
		fmt.Println("Items is empty :(")
	}
	for _, item := range items {
		fmt.Printf("<item jid=%s name=%s/>\n", item.JID, item.Name)
	}
}

// roster items
func printRoster(roster []roster2.Item) {
	if len(roster) == 0 {
		fmt.Println("Roster is empty.")
	}

	for _, item := range roster {
		fmt.Printf("Contact: %s | Group=%s, Name=%s, Subs=%s\n", item.JID, item.Group, item.Name, item.Subscription)
	}
}
