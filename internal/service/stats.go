package service

// Overview 返回全局统计总览：每个实体的总数与按状态分布。
func (s *Service) Overview() map[string]interface{} {
	return map[string]interface{}{
		"pools":       s.countPool(),
		"policies":    s.countPolicy(),
		"connections": s.countConnection(),
		"leases":      s.countLease(),
		"metrics":     s.countMetric(),
		"alerts":      s.countAlert(),
	}
}

func (s *Service) countPool() map[string]interface{} {
	items := s.store.ListPools()
	m := map[string]int{}
	for _, it := range items {
		m[it.Status]++
	}
	return map[string]interface{}{"total": len(items), "by_status": m}
}

func (s *Service) countPolicy() map[string]interface{} {
	items := s.store.ListPolicies()
	m := map[string]int{}
	for _, it := range items {
		m[it.Status]++
	}
	return map[string]interface{}{"total": len(items), "by_status": m}
}

func (s *Service) countConnection() map[string]interface{} {
	items := s.store.ListConnections()
	m := map[string]int{}
	for _, it := range items {
		m[it.State]++
	}
	return map[string]interface{}{"total": len(items), "by_state": m}
}

func (s *Service) countLease() map[string]interface{} {
	items := s.store.ListLeases()
	m := map[string]int{}
	for _, it := range items {
		m[it.Status]++
	}
	return map[string]interface{}{"total": len(items), "by_status": m}
}

func (s *Service) countMetric() map[string]interface{} {
	items := s.store.ListMetrics()
	return map[string]interface{}{"total": len(items)}
}

func (s *Service) countAlert() map[string]interface{} {
	items := s.store.ListAlerts()
	m := map[string]int{}
	for _, it := range items {
		m[it.Status]++
	}
	return map[string]interface{}{"total": len(items), "by_status": m}
}
