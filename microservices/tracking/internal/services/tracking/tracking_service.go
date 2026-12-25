package tracking

type Service struct{ Mock bool }

func (s Service) Gps() (string, bool) { return `{"accepted":true}`, s.Mock }
