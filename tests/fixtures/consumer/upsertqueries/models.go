package upsertqueries

type ExcludedKey int64

//anvil:model table=excluded var=ExcludedRecords key=ID identity=false
type ExcludedRecord struct {
	ID   ExcludedKey `anvil:"default=database"`
	Name string      `anvil:"default=database"`
}
