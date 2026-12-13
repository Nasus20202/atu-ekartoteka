package database_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestExecBatchedInsertsAcrossChunks(t *testing.T) {
	db := dbtest.Shared(t).DB
	ctx := context.Background()
	const rows = 2*database.ExecBatchSize + 7
	argSets := make([][]any, rows)
	for i := range rows {
		argSets[i] = []any{fmt.Sprintf("batch-%d", i)}
	}
	if err := database.ExecBatched(ctx, db.Writer(), `INSERT INTO "CronRun" ("key") VALUES ($1)`, argSets); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.Writer().QueryRow(ctx, `SELECT count(*) FROM "CronRun" WHERE "key" LIKE 'batch-%'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != rows {
		t.Errorf("inserted %d rows, want %d", count, rows)
	}
	if _, err := db.Writer().Exec(ctx, `DELETE FROM "CronRun" WHERE "key" LIKE 'batch-%'`); err != nil {
		t.Fatal(err)
	}
}

func TestExecBatchedReportsTheFailedStatement(t *testing.T) {
	db := dbtest.Shared(t).DB
	ctx := context.Background()
	if _, err := db.Writer().Exec(ctx, `INSERT INTO "CronRun" ("key") VALUES ('batch-dupe')`); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = db.Writer().Exec(ctx, `DELETE FROM "CronRun" WHERE "key" = 'batch-dupe'`)
	}()
	argSets := [][]any{{"batch-dupe"}, {"batch-other"}}
	if err := database.ExecBatched(ctx, db.Writer(), `INSERT INTO "CronRun" ("key") VALUES ($1)`, argSets); err == nil {
		t.Error("a duplicate key in the batch must be reported")
	}
}

func TestExecBatchedWithNoRowsIsANoOp(t *testing.T) {
	db := dbtest.Shared(t).DB
	if err := database.ExecBatched(context.Background(), db.Writer(), `INSERT INTO "CronRun" ("key") VALUES ($1)`, nil); err != nil {
		t.Errorf("empty batch: %v", err)
	}
}
