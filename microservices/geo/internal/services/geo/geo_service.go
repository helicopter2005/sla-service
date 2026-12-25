package geo

type Service struct{ Mock bool }

func (s Service) Geocode() (string, bool) { return `{"latitude":57.1522,"longitude":65.5272}`, s.Mock }
