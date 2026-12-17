package main

import (
	"context"
	"errors"
	"log"
	"time"
)

const userSyncTimeout = 10 * time.Minute

// syncAll sincroniza os usuários um por vez (limite da API Steam); a falha de um só vai para o log.
func syncAll(ctx context.Context, list func(context.Context) ([]user, error), syncOne func(context.Context, user) error) {
	us, err := list(ctx)
	if err != nil {
		log.Printf("periodic sync: %v", err)
		return
	}
	for _, u := range us {
		if ctx.Err() != nil {
			return
		}
		uctx, cancel := context.WithTimeout(ctx, userSyncTimeout)
		if err := syncOne(uctx, u); err != nil {
			log.Printf("periodic sync user %s: %v", u.ID, err)
		}
		cancel()
	}
}

// runSyncLoop espera o intervalo só depois do ciclo terminar, então ciclos nunca se sobrepõem.
// shortcut: sem tratamento de HTTP 429 da Steam; tratar quando aparecer.
func runSyncLoop(ctx context.Context, interval time.Duration, list func(context.Context) ([]user, error), syncOne func(context.Context, user) error) {
	for {
		syncAll(ctx, list, syncOne)
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}

// syncEach roda todas as sincronizações do usuário; a falha de uma não impede as outras.
func syncEach(ctx context.Context, u user, fns ...func(context.Context, user) error) error {
	var errs []error
	for _, f := range fns {
		errs = append(errs, f(ctx, u))
	}
	return errors.Join(errs...)
}
