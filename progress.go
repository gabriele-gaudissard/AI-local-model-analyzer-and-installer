package main

import (
	"fmt"
	"math"
	"time"
)

// Track only the bytes of the current file, not already cached bytes or other layers.
// A moving average limits ETA jumps. No ETA is displayed without recent transfer.
type transferMeter struct {
	at, moved    time.Time
	bytes, total int64
	rate         float64
	initialized  bool
}

func (m *transferMeter) sample(now time.Time, done, total int64) {
	if !m.initialized || done < m.bytes || total != m.total {
		*m = transferMeter{at: now, moved: now, bytes: done, total: total, initialized: true}
		return
	}
	dt := now.Sub(m.at).Seconds()
	if dt < 0.5 {
		return
	}
	delta := done - m.bytes
	if delta > 0 {
		instant := float64(delta) / dt
		if m.rate <= 0 || now.Sub(m.moved) > 8*time.Second {
			m.rate = instant
		} else {
			m.rate = .25*instant + .75*m.rate
		}
		m.moved = now
	}
	m.bytes = done
	m.at = now
}
func (m transferMeter) status(now time.Time) string {
	if !m.initialized {
		return ""
	}
	if m.total > 0 && m.bytes >= m.total {
		return "Download completato."
	}
	if now.Sub(m.moved) > 8*time.Second {
		return "In attesa di dati • Tempo residuo: —"
	}
	if m.rate <= 0 {
		return "Calcolo velocità... • Tempo residuo: —"
	}
	s := fmt.Sprintf("%.1f MB/s", m.rate/1e6)
	if m.total <= 0 {
		return s + " • Tempo residuo: —"
	}
	remaining := math.Ceil(float64(m.total-m.bytes) / m.rate)
	if math.IsInf(remaining, 0) || math.IsNaN(remaining) || remaining > 864000 {
		return s + " • Tempo residuo: —"
	}
	return s + " • Tempo residuo stimato: " + elapsed(time.Duration(remaining)*time.Second)
}
