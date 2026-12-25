package dispatch

type Service struct {
	Mock      bool
	Resources Resources
}

func (s Service) Windows() (string, bool) { return `{"windows":["2027-01-11T09:00:00+05:00"]}`, s.Mock }
func (s Service) Book() (string, bool)    { return `{"status":"simulation","order":"demo"}`, s.Mock }
func (s Service) Plan() (string, bool)    { return `{"version":1,"orders":["demo"]}`, s.Mock }
func (s Service) Status() (string, bool)  { return `{"accepted":true}`, s.Mock }
