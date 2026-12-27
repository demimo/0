package platform

import (
	"context"
	"log"
	"time"
)

// Отсечка предыдущего прохода даёт новым записям как минимум один
// интервал. Ошибка одной задачи не останавливает остальные.
func RunPeriodic(ctx context.Context, interval time.Duration, jobs ...func(time.Time) error) {
	before := time.Now()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			for _, job := range jobs {
				if err := job(before); err != nil {
					log.Printf("фоновая задача: %v", err)
				}
			}
			before = now
		}
	}
}
