package worker

import (
	"context"
	"log"
	"time"
)

func Run(ctx context.Context, name string, work func(context.Context) (bool, error)) {
	for ctx.Err() == nil {
		done, err := work(ctx)
		if err != nil {
			log.Printf("%s: %v", name, err)
		}
		if !done || err != nil {
			select {
			case <-ctx.Done():
				return
			case <-time.After(200 * time.Millisecond):
			}
		}
	}
}
