// Package status demonstrates enums generated in a separate consumer package.
package status

//anvil:enum
type Status string

const (
	Available    Status = "available"
	Discontinued Status = "discontinued"
)
