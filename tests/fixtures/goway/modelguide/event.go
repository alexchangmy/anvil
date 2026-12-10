package modelguide

import "time"

//anvil:model table=guide_events var=Events key=ID
type Event struct {
	ID        int64
	CreatedAt time.Time `anvil:"role=time,default=database"`
}
