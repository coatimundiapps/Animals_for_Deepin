package cat

import (
	"time"

	"catcursor/internal/decor"
)

// SeasonalAccessory returns the small accessory for the given date, or none
// outside winter and autumn.
func SeasonalAccessory(now time.Time) uint8 {
	switch now.Month() {
	case time.December, time.January, time.February:
		return decor.AccessoryHat
	case time.September, time.October, time.November:
		return decor.AccessoryLeaf
	}
	return decor.AccessoryNone
}

// ColorThemeIndex maps the saved CoatTheme value to a palette index.
func ColorThemeIndex(name string) uint8 {
	switch name {
	case "warm":
		return decor.PaletteWarm
	case "cool":
		return decor.PaletteCool
	case "pastel":
		return decor.PalettePastel
	case "mono":
		return decor.PaletteMono
	}
	return decor.PaletteNone
}
