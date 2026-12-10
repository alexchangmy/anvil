package eventqueries

import (
	"context"

	models "anvil.test/consumer/observerqueries"
	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/events"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/outbox"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin dispatch-event
func DispatchCreated(ctx context.Context, bus *events.Bus, id model.ID[models.Plain]) error {
	return Created.Dispatch(ctx, bus, RecordCreated{ID: id})
}

// doc-example:end dispatch-event

// doc-example:begin configured-event-producer
type PublicationService struct{ producer *events.Outbox }

func NewPublicationService(services application.Services) (*PublicationService, error) {
	producer, err := application.Resolve(services, Publications)
	if err != nil {
		return nil, err
	}
	return &PublicationService{producer: producer}, nil
}

// doc-example:end configured-event-producer

// doc-example:begin enqueue-event
func (s *PublicationService) Enqueue(ctx context.Context, tx *database.Tx, id model.ID[models.Plain]) (outbox.ID[RecordCreated], error) {
	return Created.Enqueue(ctx, tx, s.producer, RecordCreated{ID: id})
}

// doc-example:end enqueue-event

// doc-example:begin reload-event
func (s *PublicationService) Payload(ctx context.Context, db database.Executor, id outbox.ID[RecordCreated]) (value.Optional[RecordCreated], error) {
	result, err := Created.Find(ctx, db, s.producer, id)
	if err != nil {
		return value.Optional[RecordCreated]{}, err
	}
	stored, present := result.Get()
	if !present {
		return value.Optional[RecordCreated]{}, nil
	}
	payload, err := stored.Payload()
	if err != nil {
		return value.Optional[RecordCreated]{}, err
	}
	return value.Set(payload), nil
}

// doc-example:end reload-event
