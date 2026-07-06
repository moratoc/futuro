package outbox

import (
	"context"
	"log"
	"time"
)

// Dispatcher é a função chamada para cada evento pendente.
// Devolve erro se a entrega falhar — o evento será reprocessado.
type Dispatcher func(ctx context.Context, event *Event) error

// Worker processa eventos pendentes em loop com intervalo configurável.
type Worker struct {
	store      *Store
	dispatcher Dispatcher
	interval   time.Duration
	batchSize  int
}

func NewWorker(store *Store, dispatcher Dispatcher, interval time.Duration, batchSize int) *Worker {
	return &Worker{
		store:      store,
		dispatcher: dispatcher,
		interval:   interval,
		batchSize:  batchSize,
	}
}

// Run corre até o contexto ser cancelado.
func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	log.Printf("outbox worker iniciado (intervalo=%s batch=%d)", w.interval, w.batchSize)

	for {
		select {
		case <-ctx.Done():
			log.Println("outbox worker a parar")
			return
		case <-ticker.C:
			w.processBatch(ctx)
		}
	}
}

func (w *Worker) processBatch(ctx context.Context) {
	events, err := w.store.PendingBatch(ctx, w.batchSize)
	if err != nil {
		log.Printf("outbox: erro ao ler batch: %v", err)
		return
	}

	for _, e := range events {
		if err := w.dispatcher(ctx, e); err != nil {
			log.Printf("outbox: falha ao despachar evento %s (%s): %v", e.ID, e.EventType, err)
			continue
		}
		if err := w.store.MarkPublished(ctx, e.ID); err != nil {
			log.Printf("outbox: falha ao marcar evento %s como publicado: %v", e.ID, err)
		}
	}
}
