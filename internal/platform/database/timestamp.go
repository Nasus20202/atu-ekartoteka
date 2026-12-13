package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// The schema stores `timestamp(3)` without a zone; UTC was written into
// it. pgx writes the wall clock of a time.Time in any other location, so every
// value is converted to UTC before it is encoded.
type utcTimestampCodec struct {
	*pgtype.TimestampCodec
}

func (c utcTimestampCodec) PlanEncode(m *pgtype.Map, oid uint32, format int16, value any) pgtype.EncodePlan {
	plan := c.TimestampCodec.PlanEncode(m, oid, format, value)
	if plan == nil {
		return nil
	}
	return utcEncodePlan{plan}
}

type utcEncodePlan struct{ inner pgtype.EncodePlan }

func (p utcEncodePlan) Encode(value any, buf []byte) ([]byte, error) {
	valuer, ok := value.(pgtype.TimestampValuer)
	if !ok {
		return p.inner.Encode(value, buf)
	}
	timestamp, err := valuer.TimestampValue()
	if err != nil {
		return nil, err
	}
	timestamp.Time = timestamp.Time.UTC()
	return p.inner.Encode(timestamp, buf)
}

func registerUTCTimestamps(_ context.Context, conn *pgx.Conn) error {
	typeMap := conn.TypeMap()
	timestamp := &pgtype.Type{
		Name:  "timestamp",
		OID:   pgtype.TimestampOID,
		Codec: utcTimestampCodec{&pgtype.TimestampCodec{}},
	}
	typeMap.RegisterType(timestamp)
	typeMap.RegisterType(&pgtype.Type{
		Name:  "_timestamp",
		OID:   pgtype.TimestampArrayOID,
		Codec: &pgtype.ArrayCodec{ElementType: timestamp},
	})
	return nil
}
