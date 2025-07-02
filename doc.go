// Copyright 2019, LightStep Inc.

/*
Package varopt provides multiple sampling algorithms for statistical sampling.

This package contains two sampling algorithms:

1. VarOpt: An unbiased weighted sampling algorithm described in the paper
   "Stream sampling for variance-optimal estimation of subset sums"
   https://arxiv.org/pdf/0803.0473.pdf (2008), by Edith Cohen, Nick
   Duffield, Haim Kaplan, Carsten Lund, and Mikkel Thorup.
   VarOpt is a reservoir-type sampler that maintains a fixed-size sample
   and provides a mechanism for merging unequal-weight samples.
   See the varopt subdirectory for implementation.

2. Simple: An unweighted reservoir sampling algorithm using Algorithm R from
   "Random sampling with a reservoir"
   https://en.wikipedia.org/wiki/Reservoir_sampling#Algorithm_R (1985),
   by Jeffrey Vitter. See the simple subdirectory for implementation.

See https://github.com/lightstep/varopt/blob/master/README.md for
more detail.
*/
package varopt
