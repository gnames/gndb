package iooptimize

import (
	"context"
	"database/sql"
	"testing"

	"github.com/gnames/gnparser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runWorkerReparse sends one record through workerReparse and returns
// what the worker decided to save.
func runWorkerReparse(t *testing.T, r reparsed) []reparsed {
	t.Helper()
	chIn := make(chan reparsed, 1)
	chOut := make(chan reparsed, 1)
	chIn <- r
	close(chIn)
	require.NoError(t, workerReparse(context.Background(), chIn, chOut))
	close(chOut)

	var res []reparsed
	for updated := range chOut {
		res = append(res, updated)
	}
	return res
}

func TestWorkerReparse_UnparsedNames(t *testing.T) {
	const (
		unparsable = "Erythrocebus (patas)Schreber,1774 Schreber, 1774"
		virus      = "Tobacco mosaic virus"
		staleID    = "0b7a2f0e-5a0c-5d6f-9b43-1f1f6a3d7c11"
	)
	stale := sql.NullString{String: staleID, Valid: true}
	virusTrue := sql.NullBool{Bool: true, Valid: true}

	prs := gnparser.New(gnparser.NewConfig())
	require.False(t, prs.ParseName(unparsable).Parsed)
	require.True(t, prs.ParseName(virus).Virus)

	tests := []struct {
		msg   string
		input reparsed
		saved bool
	}{
		{
			msg: "stale canonical is cleared",
			input: reparsed{
				name: unparsable, canonicalID: stale, parseQuality: 3,
			},
			saved: true,
		},
		{
			msg: "stale canonical with zero quality is cleared",
			input: reparsed{
				name: unparsable, canonicalID: stale,
			},
			saved: true,
		},
		{
			msg: "stale full and stem canonicals are cleared",
			input: reparsed{
				name: unparsable, canonicalFullID: stale,
				canonicalStemID: stale,
			},
			saved: true,
		},
		{
			msg:   "stale parse quality is cleared",
			input: reparsed{name: unparsable, parseQuality: 3},
			saved: true,
		},
		{
			msg:   "name stored as unparsed is skipped",
			input: reparsed{name: unparsable},
		},
		{
			msg:   "name stored as virus is skipped",
			input: reparsed{name: virus, virus: virusTrue},
		},
		{
			msg:   "new virus is saved",
			input: reparsed{name: virus},
			saved: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.msg, func(t *testing.T) {
			tt.input.nameStringID = "name-string-id"
			res := runWorkerReparse(t, tt.input)
			if !tt.saved {
				assert.Empty(t, res)
				return
			}
			require.Len(t, res, 1)
			assert.Equal(t, "name-string-id", res[0].nameStringID)
			assert.False(t, res[0].canonicalID.Valid)
			assert.False(t, res[0].canonicalFullID.Valid)
			assert.False(t, res[0].canonicalStemID.Valid)
			assert.Zero(t, res[0].parseQuality)
		})
	}
}
