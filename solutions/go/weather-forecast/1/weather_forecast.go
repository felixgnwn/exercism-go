// Package weather provides tools to all about weathers.
package weather

var (
	// CurrentCondition represents the condition of the weather thats currently happening.
	CurrentCondition string
	// CurrentLocation represents the location of the weather thats currently happening.
	CurrentLocation  string
)

// Forecast returns a string that tells the current weather condition of that city.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
