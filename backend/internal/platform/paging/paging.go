package paging

import (
	"encoding/base64"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

type List[T any] struct {
	Data       []T     `json:"data"`
	NextCursor *string `json:"next_cursor"`
}

type Page struct {
	Limit  int
	Cursor string
}

type TimeCursor struct {
	At time.Time `json:"t"`
	ID string    `json:"i"`
}

func Encode(position any) *string {
	raw, err := json.Marshal(position)
	if err != nil {
		panic(err)
	}
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	return &encoded
}

func Decode(cursor string, into any) error {
	if cursor == "" {
		return nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err == nil {
		err = json.Unmarshal(raw, into)
	}
	if err != nil {
		return Malformed()
	}
	return nil
}

func Malformed() error {
	return problem.InvalidField("cursor", "is not a cursor returned by this API")
}

func (p Page) After() (at pgtype.Timestamptz, id pgtype.UUID, err error) {
	if p.Cursor == "" {
		return at, id, nil
	}
	var c TimeCursor
	if err := Decode(p.Cursor, &c); err != nil {
		return at, id, err
	}
	return c.Position()
}

func (c TimeCursor) Position() (at pgtype.Timestamptz, id pgtype.UUID, err error) {
	if _, err := c.At.MarshalText(); err != nil || id.Scan(c.ID) != nil || c.At.IsZero() {
		return at, id, Malformed()
	}
	return pgtype.Timestamptz{Time: c.At, Valid: true}, id, nil
}

func Cut[T, C any](rows []T, limit int, position func(T) C) List[T] {
	list := List[T]{Data: rows}
	if list.Data == nil {
		list.Data = []T{}
	}
	if len(rows) > limit {
		list.Data = rows[:limit]
		list.NextCursor = Encode(position(rows[limit-1]))
	}
	return list
}

func Whole[T any](rows []T) List[T] {
	if rows == nil {
		rows = []T{}
	}
	return List[T]{Data: rows}
}
