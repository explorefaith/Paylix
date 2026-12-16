package store

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)



var ErrInvalidCursor = errors.New("invalid cursor")


type ListQuery struct {
	Limit  int
	Cursor *ListCursor
	Search string
	From   *time.Time
	To     *time.Time
	
	Oldest bool
	
	Sort string
	
	RiskLevel string
	
	Page int
}



type ListCursor struct {
	At time.Time
	ID string
}



type ListMeta struct {
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
	Total      int64  `json:"total"`
	Page       int    `json:"page,omitempty"`
	PageSize   int    `json:"page_size,omitempty"`
	TotalPages int    `json:"total_pages,omitempty"`
}


func EncodeCursor(at time.Time, id string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(at.UTC().Format(time.RFC3339Nano) + "|" + id))
}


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
	
	
	if meta.HasMore && len(items) > 0 {
		at, id := cursor(items[len(items)-1])
		meta.NextCursor = EncodeCursor(at, id)
	}
	return items, meta, nil
}



var transactionSorts = map[string]struct{ column, direction string }{
	"":              {"occurred_at", "DESC"},
	"newest":        {"occurred_at", "DESC"},
	"oldest":        {"occurred_at", "ASC"},
	"amount_desc":   {"amount_paisa", "DESC"},
	"amount_asc":    {"amount_paisa", "ASC"},
	"provider_asc":  {"provider", "ASC"},
	"provider_desc": {"provider", "DESC"},
	"status_asc":    {"state", "ASC"},
	"status_desc":   {"state", "DESC"},
	"risk_desc":     {"risk_score", "DESC"},
	"risk_asc":      {"risk_score", "ASC"},
}

func transactionSort(q ListQuery) (column, direction string, dateSort bool) {
	spec, ok := transactionSorts[q.Sort]
	if !ok {
		spec = transactionSorts[""]
	}
	return spec.column, spec.direction, spec.column == "occurred_at"
}



func searchAmountPaisa(search string) (int64, bool) {
	value := strings.TrimSpace(search)
	value = strings.TrimPrefix(value, "৳")
	lower := strings.ToLower(value)
	for _, prefix := range []string{"bdt", "tk"} {
		if strings.HasPrefix(lower, prefix) {
			value = strings.TrimSpace(value[len(prefix):])
			break
		}
	}
	value = strings.ReplaceAll(value, ",", "")
	if value == "" {
		return 0, false
	}
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" {
		return 0, false
	}
	taka, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || taka < 0 || taka > (1<<62)/100 {
		return 0, false
	}
	paisa := int64(0)
	if len(parts) == 2 {
		frac := parts[1]
		if len(frac) == 0 || len(frac) > 2 {
			return 0, false
		}
		for _, r := range frac {
			if r < '0' || r > '9' {
				return 0, false
			}
		}
		if len(frac) == 1 {
			frac += "0"
		}
		paisa, err = strconv.ParseInt(frac, 10, 64)
		if err != nil {
			return 0, false
		}
	}
	for _, r := range parts[0] {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	return taka*100 + paisa, true
}





func (s *Store) ListTransactionsPage(ctx context.Context, merchantID, state, provider string, q ListQuery) ([]Transaction, ListMeta, error) {
	limit := q.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	clauses := []string{"transactions.merchant_id = $1"}
	args := []any{merchantID}
	add := func(value any) string {
		args = append(args, value)
		return fmt.Sprintf("$%d", len(args))
	}
	if state == "RECEIVED" {
		clauses = append(clauses, "transactions.state IN ('PENDING', 'SMS_RECEIVED', 'VALIDATION_PENDING', 'PROVISIONAL_MATCH')")
	} else if state == "DUPLICATE" {
		clauses = append(clauses, "transactions.state = 'FRAUD_SUSPECTED' AND EXISTS (SELECT 1 FROM fraud_events fe WHERE fe.merchant_id = transactions.merchant_id AND fe.transaction_id = transactions.id AND fe.kind = 'duplicate_transaction')")
	} else if state != "" {
		clauses = append(clauses, "transactions.state = "+add(state))
	}
	if provider != "" {
		clauses = append(clauses, "transactions.provider = "+add(provider))
	}
	if q.RiskLevel != "" {
		clauses = append(clauses, "transactions.risk_level = "+add(q.RiskLevel))
	}
	if q.Search != "" {
		like := "%" + q.Search + "%"
		placeholder := add(like)
		matches := []string{
			"transactions.trx_id ILIKE " + placeholder,
			"transactions.reference ILIKE " + placeholder,
			"transactions.sender_number ILIKE " + placeholder,
			"transactions.claimed_order_id ILIKE " + placeholder,
			"transactions.provider ILIKE " + placeholder,
			"EXISTS (SELECT 1 FROM payment_orders po WHERE po.merchant_id = transactions.merchant_id AND po.matched_transaction_id = transactions.id AND po.order_id ILIKE " + placeholder + ")",
		}
		if amount, ok := searchAmountPaisa(q.Search); ok {
			matches = append(matches, "transactions.amount_paisa = "+add(amount))
		}
		clauses = append(clauses, "("+strings.Join(matches, " OR ")+")")
	}
	if q.From != nil {
		clauses = append(clauses, "transactions.occurred_at >= "+add(q.From.UTC()))
	}
	if q.To != nil {
		clauses = append(clauses, "transactions.occurred_at < "+add(q.To.UTC().AddDate(0, 0, 1)))
	}
	baseWhere := strings.Join(clauses, " AND ")
	baseArgs := append([]any{}, args...)

	var total int64
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM transactions WHERE "+baseWhere, baseArgs...).Scan(&total); err != nil {
		return nil, ListMeta{}, err
	}

	column, direction, dateSort := transactionSort(q)
	pageMode := q.Page > 0
	where := baseWhere
	queryArgs := append([]any{}, baseArgs...)
	order := column + " " + direction
	if dateSort {
		order += ", transactions.id " + direction
	} else {
		order += ", transactions.occurred_at DESC, transactions.id DESC"
	}
	if !pageMode && q.Cursor != nil {
		if !dateSort {
			return nil, ListMeta{}, ErrInvalidCursor
		}
		operator := "<"
		if direction == "ASC" {
			operator = ">"
		}
		atArg := addTo(&queryArgs, q.Cursor.At.UTC())
		idArg := addTo(&queryArgs, q.Cursor.ID)
		where += fmt.Sprintf(" AND (transactions.occurred_at, transactions.id) %s (%s, %s)", operator, atArg, idArg)
	}

	sqlLimit := limit
	offset := 0
	if pageMode {
		offset = (q.Page - 1) * limit
	} else {
		sqlLimit = limit + 1
	}
	limitArg := addTo(&queryArgs, sqlLimit)
	query := "SELECT " + transactionColumns + " FROM transactions WHERE " + where +
		" ORDER BY " + order + " LIMIT " + limitArg
	if pageMode {
		query += " OFFSET " + addTo(&queryArgs, offset)
	}

	rows, err := s.pool.Query(ctx, query, queryArgs...)
	if err != nil {
		return nil, ListMeta{}, err
	}
	defer rows.Close()

	items := make([]Transaction, 0, limit)
	for rows.Next() {
		var item Transaction
		if err := rows.Scan(transactionScanTargets(&item)...); err != nil {
			return nil, ListMeta{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, ListMeta{}, err
	}

	meta := ListMeta{Total: total, PageSize: limit}
	if pageMode {
		meta.Page = q.Page
		meta.TotalPages = int((total + int64(limit) - 1) / int64(limit))
		meta.HasMore = int64(q.Page*limit) < total
	} else if !dateSort {
		meta.Page = 1
		meta.TotalPages = int((total + int64(limit) - 1) / int64(limit))
		meta.HasMore = int64(limit) < total
		if len(items) > limit {
			items = items[:limit]
		}
	} else {
		if len(items) > limit {
			items = items[:limit]
			meta.HasMore = true
		}
		if meta.HasMore && len(items) > 0 {
			last := items[len(items)-1]
			meta.NextCursor = EncodeCursor(last.OccurredAt, last.ID)
		}
	}
	return items, meta, nil
}

func addTo(args *[]any, value any) string {
	*args = append(*args, value)
	return fmt.Sprintf("$%d", len(*args))
}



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
