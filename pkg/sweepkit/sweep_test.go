package sweepkit_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Hidayathamir/storee/pkg/sweepkit"
	"github.com/stretchr/testify/require"
)

func TestEachContinuesAfterFailure(t *testing.T) {
	var seen []int64
	done, failed := sweepkit.Each(context.Background(), "test", []int64{1, 2, 3}, func(id int64) (bool, error) {
		seen = append(seen, id)
		if id == 1 {
			return false, errors.New("boom")
		}
		return id == 3, nil
	})
	require.Equal(t, []int64{1, 2, 3}, seen)
	require.Equal(t, 1, done)
	require.Equal(t, []int64{1}, failed)
}

func TestEachStopsWhenTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	done, failed := sweepkit.Each(ctx, "test", []int64{1, 2}, func(int64) (bool, error) {
		calls++
		cancel()
		return true, nil
	})
	require.Equal(t, 1, calls)
	require.Equal(t, 1, done)
	require.Empty(t, failed)
}
