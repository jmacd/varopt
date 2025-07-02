// Copyright Joshua MacDonald
// SPDX-License-Identifier: Apache-2.0

package bottomk_test

import (
	"math"
	"math/rand"
	"testing"

	"github.com/lightstep/varopt/bottomk"
	"github.com/stretchr/testify/require"
)

func TestBottomKBasic(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	sampler := bottomk.New[int](5, rng)

	// Test initial state
	require.Equal(t, 5, sampler.Capacity())
	require.Equal(t, 0, sampler.Size())
	require.Equal(t, 0, sampler.TotalCount())
	require.Equal(t, 0.0, sampler.TotalWeight())

	// Add some items
	ejected, err := sampler.Add(1, 1.0)
	require.NoError(t, err)
	require.Equal(t, 0, ejected) // No ejection when not at capacity

	ejected, err = sampler.Add(2, 2.0)
	require.NoError(t, err)
	require.Equal(t, 0, ejected)

	ejected, err = sampler.Add(3, 3.0)
	require.NoError(t, err)
	require.Equal(t, 0, ejected)

	// Check state
	require.Equal(t, 3, sampler.Size())
	require.Equal(t, 3, sampler.TotalCount())
	require.Equal(t, 6.0, sampler.TotalWeight())

	// Test Get method
	item, weight := sampler.Get(0)
	require.Equal(t, 1, item)
	require.Equal(t, 1.0, weight)

	// Test GetOriginalWeight
	require.Equal(t, 1.0, sampler.GetOriginalWeight(0))
}

func TestBottomKInvalidWeight(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	sampler := bottomk.New[int](5, rng)

	// Test negative weight
	_, err := sampler.Add(1, -1.0)
	require.Error(t, err)
	require.Equal(t, bottomk.ErrInvalidWeight, err)

	// Test NaN weight
	_, err = sampler.Add(1, math.NaN())
	require.Error(t, err)
	require.Equal(t, bottomk.ErrInvalidWeight, err)

	// Test infinite weight
	_, err = sampler.Add(1, math.Inf(1))
	require.Error(t, err)
	require.Equal(t, bottomk.ErrInvalidWeight, err)
}

func TestBottomKReset(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	sampler := bottomk.New[int](5, rng)

	// Add some items
	sampler.Add(1, 1.0)
	sampler.Add(2, 2.0)

	// Reset
	sampler.Reset()

	// Check state is reset
	require.Equal(t, 0, sampler.Size())
	require.Equal(t, 0, sampler.TotalCount())
	require.Equal(t, 0.0, sampler.TotalWeight())
	require.Equal(t, 5, sampler.Capacity()) // Capacity should remain
}

func TestBottomKCopyFrom(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	sampler1 := bottomk.New[int](5, rng)
	sampler2 := bottomk.New[int](3, rng)

	// Add items to sampler1
	sampler1.Add(1, 1.0)
	sampler1.Add(2, 2.0)

	// Copy to sampler2
	sampler2.CopyFrom(sampler1)

	// Check that sampler2 has the same state
	require.Equal(t, sampler1.Size(), sampler2.Size())
	require.Equal(t, sampler1.TotalCount(), sampler2.TotalCount())
	require.Equal(t, sampler1.TotalWeight(), sampler2.TotalWeight())
	require.Equal(t, sampler1.Capacity(), sampler2.Capacity())

	// Check items are the same
	for i := 0; i < sampler1.Size(); i++ {
		item1, weight1 := sampler1.Get(i)
		item2, weight2 := sampler2.Get(i)
		require.Equal(t, item1, item2)
		require.Equal(t, weight1, weight2)
	}
}
