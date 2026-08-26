package audit

func (r *Registry) CountByKind(kind string) (int, error) {
	list, err := r.List()
	if err != nil {
		return 0, err
	}
	count := 0
	for _, entry := range list {
		if entry.Kind == kind {
			count++
		}
	}
	return count, nil
}

func (r *Registry) Latest(kind string) (Entry, bool, error) {
	list, err := r.List()
	if err != nil {
		return Entry{}, false, err
	}
	for i := len(list) - 1; i >= 0; i-- {
		if list[i].Kind == kind {
			return list[i], true, nil
		}
	}
	return Entry{}, false, nil
}
