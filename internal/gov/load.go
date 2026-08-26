package gov

type shareBook struct {
	shares map[string]float64
}

func newShareBook() *shareBook {
	return &shareBook{shares: map[string]float64{}}
}

func (svc *Service) RegisterShare(id string, share float64) {
	svc.book.shares[id] = share
}

func (svc *Service) ShareTotal() float64 {
	total := 0.0
	for _, share := range svc.book.shares {
		total += share
	}
	return total
}

func (svc *Service) ShareCount() int {
	return len(svc.book.shares)
}

func (svc *Service) ShareOf(id string) float64 {
	return svc.book.shares[id]
}
