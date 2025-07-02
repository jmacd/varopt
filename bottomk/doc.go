// Copyright Joshua MacDonald
// SPDX-License-Identifier: Apache-2.0

/*
Package bottomk contains an implementation of bottom-k sampling, a weighted
sampling algorithm that maintains the k items with the smallest keys (weights).

Bottom-k sampling provides an alternative to VarOpt sampling with different
characteristics while maintaining the same interface for easy substitution.
The algorithm maintains a fixed-size sample of k items with the smallest
weights encountered so far.

https://dl.acm.org/doi/abs/10.1145/1269899.1254926
*/
package bottomk
