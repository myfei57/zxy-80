package breaker

func (svc *Service) Open(id string) error {
	if err := svc.store.Delete(closedKey(id)); err != nil {
		return err
	}
	svc.state.Set("breaker", "closed:"+id, "false")
	return nil
}
