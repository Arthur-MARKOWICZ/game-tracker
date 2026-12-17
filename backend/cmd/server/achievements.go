package main

import (
	"context"
	"log"
	"sync"
)

type achievementStore interface {
	playedGameIDs(ctx context.Context, userID, provider string) ([]string, error)
	upsertAchievements(ctx context.Context, userID, provider, externalGameID string, as []achievement) error
}

const achievementWorkers = 5

// syncAchievements busca as conquistas dos jogos com tempo registrado; a falha de um jogo só vai para o log.
func syncAchievements(ctx context.Context, p provider, st achievementStore, u user, providerName, externalUserID string) {
	ids, err := st.playedGameIDs(ctx, u.ID, providerName)
	if err != nil {
		log.Printf("sync achievements: %v", err)
		return
	}
	jobs := make(chan string)
	var wg sync.WaitGroup
	for range achievementWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				as, err := p.achievements(ctx, externalUserID, id)
				if err == nil {
					err = st.upsertAchievements(ctx, u.ID, providerName, id, as)
				}
				if err != nil {
					log.Printf("sync achievements game %s: %v", id, err)
				}
			}
		}()
	}
	for _, id := range ids {
		if ctx.Err() != nil {
			log.Printf("sync achievements: %v", ctx.Err()) // timeout: o restante fica para o próximo sync
			break
		}
		jobs <- id
	}
	close(jobs)
	wg.Wait()
}
