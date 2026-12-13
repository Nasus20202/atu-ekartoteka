package database_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"

	"github.com/stretchr/testify/require"
)

func TestExecBatchedInsertsAcrossChunks(t *testing.T) {
	db := dbtest.Shared(t).DB
	ctx := context.Background()
	const rows = 2*database.ExecBatchSize + 7
	argSets := make([][]any, rows)
	for i := range rows {
		argSets[i] = []any{fmt.Sprintf("batch-%d", i)}
	}
	err := database.ExecBatched(ctx, db.Writer(), `INSERT INTO "CronRun" ("key") VALUES ($1)`, argSets)
	require.NoError(t, err)
	var count int
	err = db.Writer().QueryRow(ctx, `SELECT count(*) FROM "CronRun" WHERE "key" LIKE 'batch-%'`).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, rows, count, "inserted %d rows, want %d", count, rows)
	_, err = db.Writer().Exec(ctx, `DELETE FROM "CronRun" WHERE "key" LIKE 'batch-%'`)
	require.NoError(t, err)
}

func TestExecBatchedReportsTheFailedStatement(t *testing.T) {
	db := dbtest.Shared(t).DB
	ctx := context.Background()
	_, err := db.Writer().Exec(ctx, `INSERT INTO "CronRun" ("key") VALUES ('batch-dupe')`)
	require.NoError(t, err)
	defer func() {
		_, _ = db.Writer().Exec(ctx, `DELETE FROM "CronRun" WHERE "key" = 'batch-dupe'`)
	}()
	argSets := [][]any{{"batch-dupe"}, {"batch-other"}}
	err = database.ExecBatched(ctx, db.Writer(), `INSERT INTO "CronRun" ("key") VALUES ($1)`, argSets)
	require.Error(t, err, "a duplicate key in the batch must be reported")
}

func TestExecBatchedWithNoRowsIsANoOp(t *testing.T) {
	db := dbtest.Shared(t).DB
	err := database.ExecBatched(context.Background(), db.Writer(), `INSERT INTO "CronRun" ("key") VALUES ($1)`, nil)
	require.NoError(t, err, "empty batch: %v", err)
}
