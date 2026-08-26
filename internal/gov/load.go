package gov

import "sync"

type shareBook struct {
	mu     sync.Mutex
	shares map[string]float64
}

func newShareBook() *shareBook {
	return &shareBook{shares: map[string]float64{}}
}

func (svc *Service) RegisterShare(id string, share float64) {
	svc.book.mu.Lock()
	defer svc.book.mu.Unlock()
	svc.book.shares[id] = share
}

func (svc *Service) ShareTotal() float64 {
	svc.book.mu.Lock()
	defer svc.book.mu.Unlock()
	total := 0.0
	for _, share := range svc.book.shares {
		total += share
	}
	return total
}

func (svc *Service) ShareCount() int {
	svc.book.mu.Lock()
	defer svc.book.mu.Unlock()
	return len(svc.book.shares)
}

func (svc *Service) ShareOf(id string) float64 {
	svc.book.mu.Lock()
	defer svc.book.mu.Unlock()
	return svc.book.shares[id]
}

func (svc *Service) ResetShares() {
	svc.book.mu.Lock()
	defer svc.book.mu.Unlock()
	svc.book.shares = map[string]float64{}
}
