// Copyright 2019, LightStep Inc.

package bottomk

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/lightstep/varopt/internal"
)

// BottomK implements bottom-k sampling, which maintains the k items
// with the smallest weights (keys) seen so far. This provides an
// alternative sampling strategy to VarOpt while maintaining the same
// interface for easy substitution.
type BottomK[T any] struct {
	// Random number generator
	rnd *rand.Rand

	// Items stored in a max-heap (so we can easily find and remove the largest)
	samples internal.SampleHeap[T]

	// Size of sample & scale
	capacity int

	totalCount  int
	totalWeight float64

	// Threshold for the current largest weight in the sample
	// Items with weight > threshold will not be added
	threshold float64
}

var ErrInvalidWeight = fmt.Errorf("Negative, Zero, Inf or NaN weight")

// New returns a new BottomK sampler with given capacity (i.e.,
// reservoir size) and random number generator.
func New[T any](capacity int, rnd *rand.Rand) *BottomK[T] {
	v := &BottomK[T]{}
	v.Init(capacity, rnd)
	return v
}

// Init initializes a BottomK[T] in-place, avoiding an allocation
// compared with New().
func (b *BottomK[T]) Init(capacity int, rnd *rand.Rand) {
	*b = BottomK[T]{
		capacity:  capacity,
		rnd:       rnd,
		samples:   make(internal.SampleHeap[T], 0, capacity),
		threshold: math.Inf(1), // Start with infinite threshold
	}
}

// Reset returns the sampler to its initial state, maintaining its
// capacity and random number source.
func (b *BottomK[T]) Reset() {
	b.samples = b.samples[:0]
	b.totalCount = 0
	b.totalWeight = 0
	b.threshold = math.Inf(1)
}

// CopyFrom copies the fields of `from` into this BottomK[T].
func (b *BottomK[T]) CopyFrom(from *BottomK[T]) {
	// Copy non-slice fields
	cpy := *from
	// Keep existing slices, reset
	cpy.samples = b.samples[:0]
	// Append to existing slices
	cpy.samples = append(cpy.samples, from.samples...)
	// Assign back to `b`
	*b = cpy
}

// Add considers a new observation for the sample with given weight.
// If there is an item ejected from the sample as a result, the item
// is returned to allow re-use of memory.
//
// An error will be returned if the weight is either negative or NaN.
func (b *BottomK[T]) Add(item T, weight float64) (T, error) {
	var zero T
	
	if weight <= 0 || math.IsNaN(weight) || math.IsInf(weight, 1) {
		return zero, ErrInvalidWeight
	}

	b.totalCount++
	b.totalWeight += weight

	// TODO: Implement bottom-k sampling algorithm
	// Placeholder implementation - this will be filled in with the actual algorithm
	return zero, nil
}

// Get() returns the i'th sample and its weight.
func (b *BottomK[T]) Get(i int) (T, float64) {
	if i >= len(b.samples) {
		var zero T
		return zero, 0
	}
	return b.samples[i].Sample, b.samples[i].Weight
}

// GetOriginalWeight returns the original input weight of the sample
// item that was passed to Add(). For BottomK, this is the same as
// the weight returned by Get().
func (b *BottomK[T]) GetOriginalWeight(i int) float64 {
	if i >= len(b.samples) {
		return 0
	}
	return b.samples[i].Weight
}

// Capacity returns the size of the reservoir. This is the maximum
// size of the sample.
func (b *BottomK[T]) Capacity() int {
	return b.capacity
}

// Size returns the current number of items in the sample. If the
// reservoir is full, this returns Capacity().
func (b *BottomK[T]) Size() int {
	return len(b.samples)
}

// TotalWeight returns the sum of weights that were passed to Add().
func (b *BottomK[T]) TotalWeight() float64 {
	return b.totalWeight
}

// TotalCount returns the number of calls to Add().
func (b *BottomK[T]) TotalCount() int {
	return b.totalCount
}


// Bottom-K threshold calculation using corrected weighted estimator formula:
// Add comment
// More actions


// 	// a(i) = w(i) × exp(w(i) × r_{k+1})


// 	// where r_{k+1} = -ln(R_k) and w(i) is the weight (adjusted count) for this implementation





// 	// For uniform-weight (counting) case, w(i) = 1.0 (incoming adjusted count)


// 	incomingWeight := 1.0





// 	// Convert randomness value to [0,1) range as per OTEP 235


// 	normalizedRandomness := float64(minRandomnessValueOfKeptTraces) / float64(maxRandomness)





// 	// Calculate rank: r_{k+1} = -ln(normalized_randomness)


// 	// Handle edge case where randomness approaches 0


// 	if normalizedRandomness <= 0.0 {


// 		normalizedRandomness = 1.0 / float64(maxRandomness) // Minimum non-zero value


// 	}





// 	rank := -math.Log(normalizedRandomness) / incomingWeight





// 	// Calculate adjustment factor using Bottom-K estimator formula


// 	// For uniform weights: adjustment = w(i) × exp(rank) × k


// 	adjustmentFactor := incomingWeight * math.Exp(rank) * float64(k)





// 	// The sampling probability is the inverse of the adjustment factor


// 	samplingProbability := 1.0 / adjustmentFactor

