package twilio

import "sync"

var (
	mu sync.Mutex

	inboundQueue []string

	MaxInboundConcurrency = 2
	activeInbound         = 0
)

// exported for main.go
func EnqueueInbound(callSid string) {
	mu.Lock()
	defer mu.Unlock()
	inboundQueue = append(inboundQueue, callSid)
}

func DequeueInbound() string {
	mu.Lock()
	defer mu.Unlock()
	if len(inboundQueue) == 0 {
		return ""
	}
	id := inboundQueue[0]
	inboundQueue = inboundQueue[1:]
	return id
}

func QueuePosition(callSid string) int {
	mu.Lock()
	defer mu.Unlock()
	for i, id := range inboundQueue {
		if id == callSid {
			return i
		}
	}
	return -1
}

func CanStartCall() bool {
	mu.Lock()
	defer mu.Unlock()
	return activeInbound < MaxInboundConcurrency
}

func NotifyCallStarted() {
	mu.Lock()
	activeInbound++
	mu.Unlock()
}

func NotifyCallEnded() {
	mu.Lock()
	if activeInbound > 0 {
		activeInbound--
	}
	mu.Unlock()
}
