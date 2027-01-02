package pokemongo

import (
	"github.com/matthiasharzer/go-pokestop-map/pokemongo/api"
)

type MapObjectType string

type Location struct {
	Latitude  float64
	Longitude float64
}

type MapObject struct {
	ID       string
	Type     api.MapObjectType
	Location Location
	Name     string
}
