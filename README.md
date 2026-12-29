# Hub Family Optimization

## The Problem

We are given a set of nodes on a 2D plane, an `alpha` discount factor, and a
traffic matrix `Q` where `Q[i][j]` is the amount of flow sent from node `i` to
node `j`.

The nodes must be grouped into **families**, where every family is served by a
single **hub** (one of its members). Flow between nodes travels as:

```
origin i  ->  hub of family(i)  ->  hub of family(j)  ->  destination j
```

So the total network cost is:

```
cost = sum over i, j of Q[i][j] * ( T[i][hub(i)] + alpha * T[hub(i)][hub(j)] + T[j][hub(j)] )
```

where `T[i][j]` is the Euclidean distance between nodes `i` and `j`.

Our goal is to **minimize this total cost** by choosing good families and good
hubs. Families must be valid groups (at least 3 members, and a family count
that covers all nodes).

## Our Solution

Instead of searching randomly for good seeds and hoping a lucky run finds a
low-cost solution, we solve the problem with a deterministic, math-driven
pipeline. Every decision is derived from the cost matrix, so the same input
always produces the same solution.

### 1. Build the cost structure

- Compute the Euclidean distance matrix `T`.
- Build the flow matrix `Q` from the instance file.
- Combine them into the **TQ matrix**:

```
TQ[i][j] = (Q[i][j] + Q[j][i]) * T[i][j]
```

`TQ[i][j]` is the real cost of placing nodes `i` and `j` in the same family:
distance weighted by the bidirectional traffic between them. This matrix is
the foundation of everything that follows.

### 2. Score every node mathematically

For each node, sum its whole TQ row:

```
score[i] = sum over j of TQ[i][j]
```

Nodes with a high score carry the most traffic over long distances, so they
are the best candidates to anchor a family. We sort all nodes by this score
using a quick recursive partition sort (`VeryFast`).

### 3. Build families from the sorted ranking, not random seeds

- Split the sorted node ranking into 5 equal chunks.
- Pick the **median element** of each chunk as that family's seed. The median
  is the natural center of the chunk, not a random pick.
- Reserve all seeds first, so an early family can never steal a later family's
  seed.
- Each family greedily attaches the remaining node with the smallest
  `TQ[seed][node]` value until it has its members.

This produces balanced, well-separated families directly from the data. There
is no random sampling, no repeated restarts, and no dependence on luck.

### 4. Choose the hub with a medoid calculation

For each family, the hub is chosen as the **medoid**: the member that
minimizes the sum of Manhattan distances to all other members in its family
(`KMedoids` / `PickHubs`). With one hub per family this reduces to picking the
most central member, which is deterministic and unaffected by initialization.

### 5. Improve the grouping with exact local-search deltas

`Impact` runs a deterministic local search over the family assignment:

1. For every node `i`, compute:
   - its current cost inside its family,
   - its best cost in any other family,
   - the gain `gap = currentCost - bestCost`.

2. Sort nodes by descending gain (`VeryFastAnalysis`) and only consider
   positive gains.

3. For each candidate move, evaluate the exact cost change of swapping node
   `i` with a node `j` in the target family:

```
delta = -gain(i) - gain(j) - 2 * TQ[i][j]
```

   The swap is accepted only if `delta < 0` (it strictly improves total cost).

4. Apply the best improving swap, recompute, and repeat until no improving
   swap exists — a local optimum.

Because the swap delta is computed from the precomputed TQ matrix, each move
is evaluated exactly instead of being tested blindly.

### 6. Measure the real objective

`ComputeTotalCost` evaluates the full hub-routing cost formula above, so the
reported solution is scored on the actual problem objective rather than on a
proxy.

## Why This Solves It Better Than Random Seed Search

- **No luck involved.** A random-seed search can miss good hubs/families, and
  its result changes every run. Our seeds come from the sorted traffic-weighted
  cost ranking, so they are reproducible and explainable.
- **Uses the problem structure.** The TQ matrix already encodes distance and
  flow. Ranking by TQ row sums and splitting into chunks spreads seeds over
  the whole cost landscape instead of clustering them by chance.
- **Exact improvement decisions.** Local search uses closed-form swap deltas,
  so it only accepts moves that provably lower the cost.
- **Deterministic and repeatable.** Same instance -> same solution -> same
  cost. That makes results easy to verify, compare, and debug.
- **Fast.** No thousands of random restarts are needed; the work is a handful
  of matrix passes, sorting, greedy assignment, and improving swaps.
- **Interpretable.** Each family has a seed chosen by score, a hub chosen by
  medoid distance, and every move has a numerical justification.

## Project Layout

```
main.go                          entry point: reads instance, builds model, prints families
dto/                             data structures (nodes, families, instance matrices)
service/reader.go                parses instance files
service/calc.go                  T and Q construction, TQ matrix, sorting helpers
service/Family.go                deterministic family construction
service/KMedoids.go              medoid hub selection
service/analysis.go              gain computation and exact swap local search
service/cost.go                  full hub-routing cost evaluation
service/custom_local_search.go   local-search driver
ACC_25_Instance.txt              sample instance (25 nodes)
ACC_50_Instance.txt              sample instance (50 nodes)
ACC_100_Instance.txt             sample instance (100 nodes)
belhadj_*.txt                    sample solution outputs
```

## Input Format

```
numberOfNodes 25 alpha = 0,5
node x y
0 2,979... 4,242...
...

fromNode toNode q
0 1 40
...
```

Decimals use commas, as in the provided instances.

## Usage

```bash
go run .
```

By default `main.go` loads `ACC_100_Instance.txt`. Change the filename in
`main.go` to run on another instance.

## Example Output

For the 25-node instance the families found are:

```
{23 8 4 3 13}
{20 21 7 1 5}
{9 14 17 11 10}
{15 19 24 0 6}
{2 18 12 16 22}
```

with total cost `1460068.6331756397` (see `belhadj_25.txt`).
