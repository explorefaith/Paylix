package store

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// ErrInvalidCursor means a caller's paging cursor could not be decoded. The
// handler turns it into a 400 rather than silently starting from the first page.
var ErrInvalidCursor = errors.New("invalid cursor")

// ListQuery is the shared shape of a paginated list request.
type ListQuery struct {
	Limit  int
	Cursor *ListCursor
	Search string
	From   *time.Time
	To     *time.Time
	// Oldest flips the order from newest first to oldest first.
	Oldest bool
}

// ListCursor is a keyset position: the ordering value and the id that breaks ties.
// It is opaque on the wire so the panel does not have to know the ordering.
type ListCursor struct {
	At time.Time
	ID string
}

// ListMeta tells a panel whether to ask for more and how many rows match in
// total, so it can show "1-50 of 312".
type ListMeta struct {
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
	Total      int64  `json:"total"`
}

// EncodeCursor renders a position as an opaque token.
func EncodeCursor(at time.Time, id string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(at.UTC().Format(time.RFC3339Nano) + "|" + id))
}

// DecodeCursor parses an opaque token. An empty token means "first page".
func DecodeCursor(value string) (*ListCursor, error) {
	if value == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, ErrInvalidCursor
	}
	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 || parts[1] == "" {
		return nil, ErrInvalidCursor
	}
	at, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return nil, ErrInvalidCursor
	}
	return &ListCursor{At: at, ID: parts[1]}, nil
}

// pageFilter builds the shared WHERE fragment for search, a date range and the
// cursor. Arguments are numbered from argStart+1, so the caller can put its own
// merchant and filter arguments first. The ordering column and id column are
// passed in because a table may order by a column other than created_at.
func pageFilter(q ListQuery, orderColumn, idColumn string, argStart int, searchColumns []string) (string, []any) {
	args := make([]any, 0, len(searchColumns)+4)
	next := func(value any) string {
		args = append(args, value)
		return fmt.Sprintf("$%d", argStart+len(args))
	}
	clauses := make([]string, 0, len(searchColumns)+3)
	if q.Search != "" {
		matches := make([]string, 0, len(searchColumns))
		for _, column := range searchColumns {
			matches = append(matches, column+" ILIKE "+next("%"+q.Search+"%"))
		}
		clauses = append(clauses, "("+strings.Join(matches, " OR ")+")")
	}
	if q.From != nil {
		clauses = append(clauses, orderColumn+" >= "+next(q.From.UTC()))
	}
	if q.To != nil {
		// The upper bound is exclusive, so `to` includes that whole day.
		clauses = append(clauses, orderColumn+" < "+next(q.To.UTC().AddDate(0, 0, 1)))
	}
	if q.Cursor != nil {
		operator := "<"
		if q.Oldest {
			operator = ">"
		}
		at := next(q.Cursor.At.UTC())
		id := next(q.Cursor.ID)
		clauses = append(clauses, fmt.Sprintf("(%s, %s) %s (%s, %s)", orderColumn, idColumn, operator, at, id))
	}
	return strings.Join(clauses, " AND "), args
}

// paginate runs a keyset page plus a matching count. `from` is a trusted FROM
// expression written in this package, never user input. It fetches one extra row
// to learn whether another page exists.
func paginate[T any](
	ctx context.Context,
	s *Store,
	from, columns, orderColumn, idColumn string,
	baseWhere string,
	baseArgs []any,
	searchColumns []string,
	scan func(pgx.Rows) (T, error),
	cursor func(T) (time.Time, string),
	q ListQuery,
) ([]T, ListMeta, error) {
	limit := q.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	// Count with the same filters but without the cursor.
	countWhere := baseWhere
	countArgs := append([]any{}, baseArgs...)
	countFilter, countFilterArgs := pageFilter(ListQuery{Search: q.Search, From: q.From, To: q.To},
		orderColumn, idColumn, len(countArgs), searchColumns)
	if countFilter != "" {
		countWhere += " AND " + countFilter
		countArgs = append(countArgs, countFilterArgs...)
	}
	var total int64
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM "+from+" WHERE "+countWhere, countArgs...).Scan(&total); err != nil {
		return nil, ListMeta{}, err
	}

	where := baseWhere
	args := append([]any{}, baseArgs...)
	filter, filterArgs := pageFilter(q, orderColumn, idColumn, len(args), searchColumns)
	if filter != "" {
		where += " AND " + filter
		args = append(args, filterArgs...)
	}
	direction := "DESC"
	if q.Oldest {
		direction = "ASC"
	}
	args = append(args, limit+1)
	query := "SELECT " + columns + " FROM " + from + " WHERE " + where +
		" ORDER BY " + orderColumn + " " + direction + ", " + idColumn + " " + direction +
		fmt.Sprintf(" LIMIT $%d", len(args))

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, ListMeta{}, err
	}
	defer rows.Close()

	items := make([]T, 0, limit)
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, ListMeta{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, ListMeta{}, err
	}

	meta := ListMeta{Total: total}
	if len(items) > limit {
		items = items[:limit]
		meta.HasMore = true
	}
	// The cursor points at the last returned row, so the next page continues
	// exactly after it.
	if meta.HasMore && len(items) > 0 {
		at, id := cursor(items[len(items)-1])
		meta.NextCursor = EncodeCursor(at, id)
	}
	return items, meta, nil
}

// ListTransactionsPage returns one page of transactions with search, a date
// range, sorting and a total count.
func (s *Store) ListTransactionsPage(ctx context.Context, merchantID, state, provider string, q ListQuery) ([]Transaction, ListMeta, error) {
	clauses := []string{"merchant_id = $1"}
	args := []any{merchantID}
	if state != "" {
		args = append(args, state)
		clauses = append(clauses, fmt.Sprintf("state = $%d", len(args)))
	}
	if provider != "" {
		args = append(args, provider)
		clauses = append(clauses, fmt.Sprintf("provider = $%d", len(args)))
	}
	return paginate(ctx, s, "transactions", transactionColumns, "created_at", "id",
		strings.Join(clauses, " AND "), args,
		[]string{"trx_id", "reference", "sender_number", "claimed_order_id"},
		func(rows pgx.Rows) (Transaction, error) {
			var item Transaction
			err := rows.Scan(transactionScanTargets(&item)...)
			return item, err
		},
		func(item Transaction) (time.Time, string) { return item.CreatedAt, item.ID }, q)
}

// ListOrdersPage returns one page of orders. Orders are ordered by updated_at,
// because the review queue is about what changed most recently.
func (s *Store) ListOrdersPage(ctx context.Context, merchantID, state string, q ListQuery) ([]PaymentOrder, ListMeta, error) {
	clauses := []string{"merchant_id = $1"}
	args := []any{merchantID}
	if state != "" {
		args = append(args, state)
		clauses = append(clauses, fmt.Sprintf("state = $%d", len(args)))
	}
	return paginate(ctx, s, "payment_orders", orderColumns, "updated_at", "id",
		strings.Join(clauses, " AND "), args,
		[]string{"order_id", "reference"},
		func(rows pgx.Rows) (PaymentOrder, error) {
			var item PaymentOrder
			err := rows.Scan(orderScanTargets(&item)...)
			return item, err
		},
		func(item PaymentOrder) (time.Time, string) { return item.UpdatedAt, item.ID }, q)
}
