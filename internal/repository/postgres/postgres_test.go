package postgres

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/liss-ai/url-shortener/internal/domain"
)

func TestMapSaveError(t *testing.T) {
	tests := []struct {
		name    string
		in      error
		want    error
		sameErr bool
	}{
		{
			name: "short code unique constraint",
			in: &pgconn.PgError{
				Code:           "23505",
				ConstraintName: "links_short_code_key",
			},
			want: domain.ErrShortCodeConflict,
		},
		{
			name: "original url unique constraint",
			in: &pgconn.PgError{
				Code:           "23505",
				ConstraintName: "links_original_url_key",
			},
			want: domain.ErrOriginalURLConflict,
		},
		{
			name: "primary key constraint",
			in: &pgconn.PgError{
				Code:           "23505",
				ConstraintName: "links_pkey",
			},
			want: domain.ErrShortCodeConflict,
		},
		{
			name: "other postgres error",
			in: &pgconn.PgError{
				Code:           "23503",
				ConstraintName: "links_original_url_key",
			},
			sameErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapSaveError(tt.in)
			if tt.sameErr {
				if got != tt.in {
					t.Fatalf("expected the same error instance, got %v", got)
				}
				return
			}

			if !errors.Is(got, tt.want) {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}
