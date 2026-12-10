package tooling_test

import (
	"context"

	"anvil.test/consumer/models"
	"anvil.test/consumer/tooling"
	"github.com/alexchangmy/anvil/database"
)

// The editor example uses the assignment factory without generated model APIs.
func createRecordExample(ctx context.Context, writer database.Transactor) (models.WriteRecord, error) {
	records, err := tooling.Records()
	if err != nil {
		return models.WriteRecord{}, err
	}
	return records.Create(ctx, writer)
}
