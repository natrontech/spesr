package auth

import (
	"context"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"golang.org/x/time/rate"

	"github.com/natrontech/spesr/backend/internal/apperror"
	"github.com/natrontech/spesr/backend/internal/httpserver"
)

const (
	// maxParallel is how many requests of one user run at once, since each may hold a whole receipt in memory
	maxParallel = 4
	// maxWait is how long further requests of the same user wait for a running one to end
	maxWait = 30 * time.Second
	// dailyBudget is how often a user may call each metered operation within a day, which is far more than anyone needs
	dailyBudget = 100
)

// limits keeps what each user is using, in memory because only one server runs at a time
type limits struct {
	// slots has a channel for each user ID, which holds an element for every running request
	slots sync.Map
	// budgets has a rate limiter for each budgetKey
	budgets sync.Map
}

type budgetKey struct{ userID, operationID string }

// acquire waits until the user has a free slot and returns the function that frees it again
func (l *limits) acquire(ctx context.Context, userID string) (release func(), err error) {
	ctx, cancel := context.WithTimeout(ctx, maxWait)
	defer cancel()
	slots, _ := l.slots.LoadOrStore(userID, make(chan struct{}, maxParallel))
	running := slots.(chan struct{})
	select {
	case running <- struct{}{}:
		return func() { <-running }, nil
	case <-ctx.Done():
		return nil, apperror.TooManyRequests("Too many requests at once")
	}
}

// Metered is SignedIn for operations that store something for good or cost money, which each user has a daily budget for
func (s *Service) Metered() huma.Middlewares {
	return append(s.SignedIn(), func(ctx huma.Context, next func(huma.Context)) {
		key := budgetKey{From(ctx.Context()).UserID, ctx.Operation().OperationID}
		budget, _ := s.limits.budgets.LoadOrStore(key, rate.NewLimiter(rate.Every(24*time.Hour/dailyBudget), dailyBudget))
		if !budget.(*rate.Limiter).Allow() {
			httpserver.WriteError(ctx, apperror.TooManyRequests("You did this too often today, so try again later"))
			return
		}
		next(ctx)
	})
}
