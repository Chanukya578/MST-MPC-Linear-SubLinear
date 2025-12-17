# Minimum Spanning Tree in Massively Parallel Computation (MPC)

## Overview

This project implements and analyzes distributed algorithms for finding the **Minimum Spanning Tree (MST)** of large-scale graphs using the **Massively Parallel Computation (MPC)** model.

The MPC model is designed to handle massive datasets that do not fit into the memory of a single machine. We explore two distinct memory regimes:

1.  **Near-Linear Memory Regime:** $S \in \tilde{\Theta}(n)$ (Memory proportional to the number of vertices).
2.  **Strongly Sub-Linear Memory Regime:** $S = O(n^\alpha)$ for $0 < \alpha < 1$ (Memory strictly less than the number of vertices).

The implementation simulates a distributed environment using **Go (Golang)** concurrency primitives (goroutines and channels) to model independent machines and network message passing.

## Project Structure

```
.
├── near-linear-regime/         # Implementation for S ~ O(n)
│   ├── src/                    # Go source code, Python scripts
│   ├── docs/                   # Theoretical background slides
│   └── plots/                  # Performance benchmarks
├── sub-linear-regime/          # Implementation for S = O(n^alpha)
│   ├── src/                    # Go source code (Aggregation Tree logic)
│   ├── scripts/                # Python graph generation/verification
│   └── plots/                  # Performance benchmarks
├── final_report.pdf            # Detailed project report
└── final_slides.pdf            # Presentation slides
```

-----

## 1\. Near-Linear Memory Regime

### Algorithm: Parallel Kruskal’s with Graph Sketching

In this regime, each machine has enough memory to store data linear to the number of vertices ($n$). We implement a parallelized version of Kruskal's algorithm that achieves **$O(1)$ theoretical MPC rounds**.

#### Key Techniques

  * **Graph Sketching:** Instead of querying edges directly, machines compute compressed "sketches" ($L_0$-samplers) of the graph using XOR sums of random edge IDs. This allows identifying a cut-edge (outgoing edge) using only $O(\log^3 n)$ space.
  * **Prefix Forests:** The sorted edges are divided into chunks. The algorithm computes the MST by checking if edges in chunk $E_i$ connect components that are disconnected in the forest formed by previous chunks $E_0 \cup \dots \cup E_{i-1}$.

#### Implementation Details

  * **Phase 1 (Distributed Sketching):** Machines independently compute sketches for their assigned vertices using consistent hashing.
  * **Phase 2 (Coordinator):** The coordinator aggregates sketches to virtually reconstruct connected components and identify "forests" for specific edge prefixes.
  * **Phase 3 (Parallel Filtering):** Machines filter their local edge chunks against the computed forests to identify final MST edges in parallel.

### How to Run

Prerequisites: Go 1.25+, Python 3 (for graph generation and plotting).

```bash
cd near-linear-regime/src

# Option 1: Run a single specific test
# Generate a graph (V=1000, E=5000)
python3 create_graph.py -v 1000 -e 5000 -o graph.txt
# Run the Go solver
go run . graph.txt
# Verify results against a Python Kruskal implementation
python3 kruskal.py graph.txt

# Option 2: Run the full evaluation suite (Benchmarks)
# This runs experiments scaling Vertices and Density
./run_evaluation.sh

# Plot the results (requires pandas, seaborn, matplotlib)
python3 plot_results.py
```

-----

## 2\. Strongly Sub-Linear Memory Regime

### Algorithm: Randomized Borůvka with Aggregation Trees

In this regime, a single machine cannot even store the list of all vertices. We implement a hierarchical **Aggregation Tree** approach to perform **Borůvka’s algorithm** in **$O(\log n)$ rounds**.

#### Key Techniques

  * **Aggregation Tree:** Since no single machine can hold the global state, machines are arranged in a tree structure. Leaf nodes hold graph partitions; internal nodes aggregate candidate edges.
  * **Red/Blue Filtering:** To reduce communication volume, vertices are randomly colored Red or Blue in every phase. Only edges connecting Red vertices to Blue vertices are considered as candidates for the Minimum Outgoing Edge (MOE).
  * **Convergecast & Broadcast:** The algorithm alternates between bubbling candidate edges up to the root (Convergecast) and broadcasting merged fragment IDs down to the leaves.

#### Implementation Details

  * **Leaf Nodes:** Calculate MOEs for local fragments and filter based on Red/Blue coloring.
  * **Root Node:** Validates edges, merges fragments, and generates updates.
  * **Shared Randomness:** Simulated using a global seed and round numbers to ensure all distributed nodes agree on vertex colors without communication.

### How to Run

```bash
cd sub-linear-regime

# Option 1: Run a single specific test
# Generate a graph
python3 scripts/create-graph.py 1000 5000 data/graph.txt
# Run the Go solver (alpha = 0.5)
cd src
go run . ../data/graph.txt ../out.txt 0.5
cd ..

# Option 2: Run the full evaluation suite
# This generates graphs, runs the simulation, and verifies correctness
./run_evaluation.sh

# Plot the results
python3 plot_results.py
```

-----

## Performance & Analysis

The project includes detailed analysis scripts (`analysis.go`) that track:

  * **Execution Time:** Wall-clock time for computation.
  * **Communication Complexity:** Total bytes transferred (Upward vs. Downward).
  * **Logical Rounds:** The number of phases required to converge.

### Summary of Results

1.  **Correctness:** Both implementations achieve 100% correctness (verified against sequential Kruskal's) across all test densities.
2.  **Near-Linear:** \* Achieves $O(1)$ round complexity theoretically.
      * Scales linearly with $N$ in terms of execution time.
3.  **Sub-Linear:**
      * Exhibits $O(\log n)$ round complexity.
      * Highly effective for dense graphs; execution time remains stable despite higher communication overhead.

## Resources

  * **Course:** Distributed Systems (Monsoon 2025)
  * **Reference Material:**
      * Ghaffari, M. *Massively Parallel Algorithms*. (MIT CSAIL).
      * Kuhn, F. *Massively Parallel Computations*. (University of Freiburg).

## Contributors

  * Saketh Reddy Vemula
  * Viswanath Vuppala
  * Chanukya SVSK