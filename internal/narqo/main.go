// Package narqo Code from: https://github.com/narqo/playground-go/tree/master/osx-core-location
package narqo

import (
	"fmt"
)

func GetLocationFromC() {
	loc, err := CurrentLocation()
	fmt.Printf("got location: latitude %f, logitude %f, err %v\n", loc.Coordinate.Latitude, loc.Coordinate.Longitude, err)
}
