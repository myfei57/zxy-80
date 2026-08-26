package gov

import "strconv"

func (svc *Service) SetTarget(id string, hz float64) error {
	if hz <= 0 || hz > 60 {
		return ErrTargetOutOfRange
	}
	if err := svc.store.Put(targetKey(id), formatHz(hz)); err != nil {
		return err
	}
	svc.state.Set("gov", "target:"+id, formatHz(hz))
	return nil
}

func (svc *Service) Target(id string) float64 {
	raw, ok := svc.store.Get(targetKey(id))
	if !ok {
		return 50.0
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 50.0
	}
	return value
}

func formatHz(hz float64) string {
	return strconv.FormatFloat(hz, 'f', 2, 64)
}
