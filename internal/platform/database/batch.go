package database

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// ExecBatchSize bounds how many statements one pipelined batch carries, so a
// bulk write stays a handful of round trips without holding a whole file in
// one pipeline.
const ExecBatchSize = 1000

// ExecBatched runs one statement per argument set on q, pipelined in chunks
// of ExecBatchSize. It is the bulk-write path for imports: the statement is
// a sqlc-generated query from a store package, only the pipelining lives
// here, at the pgx boundary.
func ExecBatched(ctx context.Context, q Querier, sql string, argSets [][]any) error {
	for start := 0; start < len(argSets); start += ExecBatchSize {
		end := min(start+ExecBatchSize, len(argSets))
		batch := &pgx.Batch{}
		for _, args := range argSets[start:end] {
			batch.Queue(sql, args...)
		}
		results := q.SendBatch(ctx, batch)
		var firstErr error
		for range argSets[start:end] {
			if _, err := results.Exec(); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		closeErr := results.Close()
		if firstErr != nil {
			return firstErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}
