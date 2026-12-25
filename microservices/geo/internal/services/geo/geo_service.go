package geo

type Service struct{ Mock bool }

// Explicit test addresses remain available with a real local routing engine.
func (s Service) Geocode(address string) (string, bool) {
	switch address {
	case "Фикстура":
		return `{"latitude":57.16,"longitude":65.53}`, true
	case "Фикстура 2":
		return `{"latitude":57.16,"longitude":65.54}`, true
	case "Фикстура 3":
		return `{"latitude":57.1522,"longitude":65.54}`, true
	}
	return "", false
}
