package dispatch

type Service struct {
	Mock      bool
	Resources Resources
}

func (s Service) Plan() (string, bool)   { return `{"version":1,"orders":["demo"]}`, s.Mock }
func (s Service) Status() (string, bool) { return `{"accepted":true}`, s.Mock }
