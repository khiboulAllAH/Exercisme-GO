// Package weather ...
package weather

var (
	// CurrentCondition represente les conditions actuelles de la localité.
	CurrentCondition string
	// CurrentLocation represente la ville actuelle.
	CurrentLocation  string
)

// Forecast returne les conditions météo actuelles d'une ville donné en parametres.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
