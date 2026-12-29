package rtpconn

// rtpMetrics holds aggregated RTP metrics across all web clients.
type rtpMetrics struct {
	Clients    int
	UpTracks   int
	DownTracks int
	TotalLoss  float64
	MaxRttMs   float64
}

// AggregateRtpMetrics returns aggregated metrics for all active web clients.
func AggregateRtpMetrics() rtpMetrics {
	var m rtpMetrics
	webClients.Range(func(key, value interface{}) bool {
		c, ok := value.(*webClient)
		if !ok {
			return true
		}
		m.Clients++
		cs := c.GetStats()
		for _, up := range cs.Up {
			m.UpTracks += len(up.Tracks)
			for _, t := range up.Tracks {
				m.TotalLoss += t.Loss
			}
		}
		for _, down := range cs.Down {
			m.DownTracks += len(down.Tracks)
			for _, t := range down.Tracks {
				m.TotalLoss += t.Loss
				if t.Rtt > 0 {
					rttMs := float64(t.Rtt) / 1e6
					if rttMs > m.MaxRttMs {
						m.MaxRttMs = rttMs
					}
				}
			}
		}
		return true
	})
	return m
}