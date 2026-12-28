package pokemongo

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Khan/genqlient/graphql"
	"github.com/golang/geo/s2"
	"github.com/matthiasharzer/go-pokestop-map/pokemongo/api"
	"github.com/matthiasharzer/service-kit/logging"
)

const graphqlEndpoint = "https://niantic-social-api.nianticlabs.com/graphql"

func iterMapObjectsResponse(response *api.GetMapObjectsResponse) []api.MapObject {
	var mapObjects []api.MapObject
	for _, s2CellObject := range response.RealityChannelMapObjectsByS2Cells.MapObjectsByS2CellsAndTypes {
		for _, typedMapObject := range s2CellObject.MapObjectsByType {
			for _, mapObject := range typedMapObject.MapObjects {
				mapObjects = append(mapObjects, mapObject)
			}
		}
	}
	return mapObjects
}

type wayspotObjectCommon struct {
	location Location
	name     string
}

func getWayspotCommon(mapObject api.MapObject) *wayspotObjectCommon {
	pokestop := mapObject.GetPgoPokestop()
	if pokestop != nil && pokestop.Location != nil {
		return &wayspotObjectCommon{
			location: Location{
				Latitude:  pokestop.Location.Latitude,
				Longitude: pokestop.Location.Longitude,
			},
			name: *pokestop.Name,
		}
	}

	gym := mapObject.GetPgoGym()
	if gym != nil && gym.Location != nil {
		return &wayspotObjectCommon{
			location: Location{
				Latitude:  gym.Location.Latitude,
				Longitude: gym.Location.Longitude,
			},
			name: *gym.Name,
		}
	}

	powerspot := mapObject.GetPgoPowerspot()
	if powerspot != nil && powerspot.Location != nil {
		return &wayspotObjectCommon{
			location: Location{
				Latitude:  powerspot.Location.Latitude,
				Longitude: powerspot.Location.Longitude,
			},
			name: *powerspot.Name,
		}
	}

	return nil
}

type Client struct {
	ctx           context.Context
	graphqlClient *graphql.Client
}

func NewClient(ctx context.Context) *Client {
	client := graphql.NewClient(
		graphqlEndpoint,
		http.DefaultClient,
	)
	return &Client{
		ctx:           ctx,
		graphqlClient: &client,
	}
}

func (c *Client) buildInput(cells []s2.CellID, mapObjectTypes []api.MapObjectType, level int) api.RealityChannelMapObjectsByS2CellsInput {
	sourcesByCells := make([]api.SourcesByS2CellInput, len(cells))

	source := api.MapObjectSourceInput{
		Name:      "PGO",
		DropTypes: mapObjectTypes,
	}

	for i, cell := range cells {
		sourcesByCells[i] = api.SourcesByS2CellInput{
			S2CellId: strconv.FormatUint(uint64(cell), 10),
			Sources: []api.MapObjectSourceInput{
				source,
			},
		}
	}

	return api.RealityChannelMapObjectsByS2CellsInput{
		S2CellLevel:      level,
		SourcesByS2Cells: sourcesByCells,
	}
}

func (c *Client) FindWayspots(cells []s2.CellID) ([]MapObject, error) {
	if len(cells) == 0 {
		return nil, fmt.Errorf("no cells provided")
	}
	var cellLevel = cells[0].Level()
	for _, cell := range cells {
		if cell.Level() != cellLevel {
			return nil, fmt.Errorf("all cells must be at the same level, got levels %d and %d", cellLevel, cell.Level())
		}
	}
	inputs := c.buildInput(cells, []api.MapObjectType{
		api.MapObjectTypePgoPokestop,
		api.MapObjectTypePgoGym,
		api.MapObjectTypePgoPowerspot,
	}, cellLevel)

	response, err := api.GetMapObjects(c.ctx, *c.graphqlClient, inputs)
	if err != nil {
		return nil, fmt.Errorf("failed to get map objects: %w", err)
	}

	var mapObjects []MapObject
	for _, apiMapObject := range iterMapObjectsResponse(response) {
		wayspotCommon := getWayspotCommon(apiMapObject)
		if wayspotCommon == nil {
			logging.Warn("MapObject has no wayspot common data, skipping", "mapObjectId", apiMapObject.Id, "mapObjectType", apiMapObject.MapObjectType)
			continue
		}
		mapObjects = append(mapObjects, MapObject{
			ID:       apiMapObject.Id,
			Type:     *apiMapObject.MapObjectType,
			Location: wayspotCommon.location,
			Name:     wayspotCommon.name,
		})
	}

	return mapObjects, nil
}
