package eventqueries

import "github.com/alexchangmy/anvil/outbox"

// EventLink verifies that a payload-owned message ID remains usable as an
// ordinary generated model field, including codecs, predicates and draft setters.
// It is a consumer fixture record, not an outbox delivery or acknowledgement API.
//
//anvil:model table=event_links var=Links key=ID identity=false
type EventLink struct {
	ID        int64
	MessageID outbox.ID[RecordCreated]
}
