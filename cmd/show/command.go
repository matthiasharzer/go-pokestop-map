package show

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/matthiasharzer/go-pokestop-map/pokemongo"
	"github.com/matthiasharzer/go-pokestop-map/s2"
	"github.com/spf13/cobra"
)

var level = 15

func init() {
	Command.Flags().IntVarP(&level, "level", "l", level, "S2 cell level")
}

func parseLocationArgs(args []string) (float64, float64, error) {
	lat, err := strconv.ParseFloat(args[0], 64)
	if err != nil {
		return 0, 0, err
	}
	lng, err := strconv.ParseFloat(args[1], 64)
	if err != nil {
		return 0, 0, err
	}
	return lat, lng, nil
}

func distSq(p1, p2 pokemongo.Location) float64 {
	dLat := p1.Latitude - p2.Latitude
	dLng := p1.Longitude - p2.Longitude
	return dLat*dLat + dLng*dLng
}

var Command = &cobra.Command{
	Use:   "show",
	Short: "Show wayspots at a given location",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		lat, lng, err := parseLocationArgs(args)
		if err != nil {
			return err
		}

		client := pokemongo.NewClient(context.Background())
		cells := s2.GetSurroundingCells(lat, lng, level)

		wayspots, err := client.FindWayspots(cells)
		if err != nil {
			return fmt.Errorf("failed to find wayspots: %w", err)
		}
		target := pokemongo.Location{Latitude: lat, Longitude: lng}

		slices.SortFunc(wayspots, func(a, b pokemongo.MapObject) int {
			return cmp.Compare(distSq(a.Location, target), distSq(b.Location, target))
		})

		for _, wayspot := range wayspots {
			fmt.Printf("ID: %s, Type: %s, Name: %s, Location: (%f, %f)\n",
				wayspot.ID,
				wayspot.Type,
				wayspot.Name,
				wayspot.Location.Latitude,
				wayspot.Location.Longitude,
			)
		}

		return nil
	},
}
