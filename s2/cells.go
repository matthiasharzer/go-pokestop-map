package s2

import (
	"github.com/golang/geo/s1"
	"github.com/golang/geo/s2"
)

const earthRadiusMeters = 6371010.0

func GetSurroundingCells(lat, lng float64, level int) []s2.CellID {
	latLng := s2.LatLngFromDegrees(lat, lng)
	center := s2.CellIDFromLatLng(latLng).Parent(level)

	neighbors := center.AllNeighbors(level)

	result := make([]s2.CellID, 0, len(neighbors)+1)
	result = append(result, center)
	result = append(result, neighbors...)
	return result
}

func GetCellsInRadius(lat, lng, radiusMeters float64, level int) s2.CellUnion {
	center := s2.PointFromLatLng(s2.LatLngFromDegrees(lat, lng))
	angle := s1.Angle(radiusMeters / earthRadiusMeters)
	capFromAngle := s2.CapFromCenterAngle(center, angle)

	coverer := &s2.RegionCoverer{
		MinLevel: level,
		MaxLevel: level,
		MaxCells: 100,
	}
	return coverer.Covering(capFromAngle)
}
