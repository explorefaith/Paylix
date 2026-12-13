package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// ListProviders returns the provider catalog. Disabled providers are included so
// the dashboard can show that a provider exists but is switched off.
func (s *Store) ListProviders(ctx context.Context) ([]ProviderInfo, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT provider, display_name, enabled, sender_addresses, parser_version,
		        min_amount_paisa, max_amount_paisa, confirmed, COALESCE(notes, '')
		 FROM provider_catalog ORDER BY display_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	providers := []ProviderInfo{}
	for rows.Next() {
		var provider ProviderInfo
		if err := rows.Scan(&provider.Provider, &provider.DisplayName, &provider.Enabled,
			&provider.SenderAddresses, &provider.ParserVersion, &provider.MinAmountPaisa,
			&provider.MaxAmountPaisa, &provider.Confirmed, &provider.Notes); err != nil {
			return nil, err
		}
		providers = append(providers, provider)
	}
	return providers, rows.Err()
}

// ProvidersByAddress returns the catalog entries whose known sender addresses
// include this originating address. It matches on the real address only.
func (s *Store) ProvidersByAddress(ctx context.Context, address string) ([]string, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT provider FROM provider_catalog
		 WHERE enabled AND EXISTS (
		   SELECT 1 FROM unnest(sender_addresses) AS known
		   WHERE lower(known) = lower($1))
		 ORDER BY provider`, address)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	providers := []string{}
	for rows.Next() {
		var provider string
		if err := rows.Scan(&provider); err != nil {
			return nil, err
		}
		providers = append(providers, provider)
	}
	return providers, rows.Err()
}

// GetProvider returns one catalog entry.
func (s *Store) GetProvider(ctx context.Context, provider string) (ProviderInfo, error) {
	var info ProviderInfo
	err := s.pool.QueryRow(ctx,
		`SELECT provider, display_name, enabled, sender_addresses, parser_version,
		        min_amount_paisa, max_amount_paisa, confirmed, COALESCE(notes, '')
		 FROM provider_catalog WHERE provider = $1`, provider).
		Scan(&info.Provider, &info.DisplayName, &info.Enabled, &info.SenderAddresses,
			&info.ParserVersion, &info.MinAmountPaisa, &info.MaxAmountPaisa, &info.Confirmed, &info.Notes)
	if errors.Is(err, pgx.ErrNoRows) {
		return ProviderInfo{}, ErrNotFound
	}
	return info, err
}

// ProviderEnabled reports whether a provider is present and enabled. An unknown
// provider is not enabled, which keeps an unconfigured provider from being
// processed at all.
func (s *Store) ProviderEnabled(ctx context.Context, provider string) (bool, error) {
	var enabled bool
	err := s.pool.QueryRow(ctx,
		`SELECT enabled FROM provider_catalog WHERE provider = $1`, provider).Scan(&enabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return enabled, err
}
