package twilio

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	Agent "sf1/voice-agent/backend/models"

	"go.mongodb.org/mongo-driver/bson"
)

// Maximum concurrent dials per Agent (adjustable)
const PerAgentConcurrency = 2

// Maximum queue size
const QueueSize = 128

// OutboundTask represents a single outbound dial task
type OutboundTask struct {
	AgentID      string
	To           string
	CallID       string
	Instructions string
	Attempts     int
	MaxAttempts  int
}

// OutboundScheduler schedules all outbound calls
type OutboundScheduler struct {
	mu         sync.Mutex
	store      *Agent.Store
	svc        *OutboundService
	userQueues map[string]chan OutboundTask
}

// Global scheduler (shared across multiple requests)
var globalOutboundScheduler *OutboundScheduler
var schedulerOnce sync.Once

// Initialize global scheduler
func GetGlobalOutboundScheduler(store *Agent.Store) *OutboundScheduler {
	schedulerOnce.Do(func() {
		svc, err := NewOutboundService(store)
		if err != nil {
			log.Printf("[outbound] ⚠️  failed to create OutboundService: %v", err)
			// Initialize with nil svc - will be checked in runAgentQueue
		}
		globalOutboundScheduler = &OutboundScheduler{
			store:      store,
			svc:        svc,
			userQueues: make(map[string]chan OutboundTask),
		}
		log.Printf("[outbound] ✅ OutboundScheduler initialized")
	})
	return globalOutboundScheduler
}

func (q *OutboundScheduler) Enqueue(ctx context.Context, task OutboundTask) {
	if task.MaxAttempts <= 0 {
		task.MaxAttempts = Agent.DefaultOutboundMaxAttempts
	}
	q.mu.Lock()

	ch, exists := q.userQueues[task.AgentID]
	if !exists {
		ch = make(chan OutboundTask, QueueSize)
		q.userQueues[task.AgentID] = ch
		go q.runAgentQueue(ctx, task.AgentID, ch)
	}

	q.mu.Unlock()

	ch <- task
}

func (q *OutboundScheduler) runAgentQueue(ctx context.Context, agentID string, ch chan OutboundTask) {
	sem := make(chan struct{}, PerAgentConcurrency)

	for {
		select {
		case <-ctx.Done():
			log.Printf("[outbound][%s] agent queue shutting down", agentID)
			return

		case task := <-ch:
			sem <- struct{}{} // acquire a slot

			go func(tsk OutboundTask) {
				defer func() { <-sem }()

				attempt := tsk.Attempts + 1
				log.Printf("[outbound][%s] processing task: dialing %s (callID=%s) attempt %d/%d",
					tsk.AgentID, tsk.To, tsk.CallID, attempt, tsk.MaxAttempts)

				if q.svc == nil {
					q.handleFailure(ctx, tsk, attempt, errors.New("outbound service not initialized"))
					return
				}

				if err := q.processTask(ctx, tsk, attempt); err != nil {
					q.handleFailure(ctx, tsk, attempt, err)
					return
				}

				q.handleSuccess(ctx, tsk, attempt)
			}(task)
		}
	}
}

func (q *OutboundScheduler) processTask(ctx context.Context, task OutboundTask, attempt int) error {
	if q.svc == nil {
		return errors.New("outbound service not initialized")
	}

	twResp, err := q.svc.DialOutboundCall(ctx, task.AgentID, task.To, task.CallID, attempt)
	if err != nil {
		return err
	}

	if twResp == nil {
		return errors.New("twilio response nil")
	}

	log.Printf("[outbound][%s] ✅ Call successfully reached Twilio: sid=%s, status=%s", task.AgentID, twResp.Sid, twResp.Status)
	return nil
}

func (q *OutboundScheduler) handleFailure(ctx context.Context, task OutboundTask, attempt int, dialErr error) {
	maxAttempts := task.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = Agent.DefaultOutboundMaxAttempts
	}

	retry := attempt < maxAttempts
	log.Printf("[outbound][%s] dial attempt %d/%d failed: %v", task.AgentID, attempt, maxAttempts, dialErr)

	set := bson.M{
		"attempts":  attempt,
		"updatedAt": time.Now(),
	}

	if retry {
		set["status"] = "PENDING"
	} else {
		set["status"] = "FAILED"
		set["endedAt"] = time.Now()
	}

	if _, err := q.store.Calls().UpdateByID(ctx, task.CallID, bson.M{"$set": set}); err != nil {
		log.Printf("[outbound] failed to update call %s attempts: %v", task.CallID, err)
	}

	if retry {
		task.Attempts = attempt
		q.Enqueue(ctx, task)
	}
}

func (q *OutboundScheduler) handleSuccess(ctx context.Context, task OutboundTask, attempt int) {
	set := bson.M{
		"attempts":  attempt,
		"updatedAt": time.Now(),
	}
	if _, err := q.store.Calls().UpdateByID(ctx, task.CallID, bson.M{"$set": set}); err != nil {
		log.Printf("[outbound] failed to record success attempt for call %s: %v", task.CallID, err)
	}
}
