# Minimum Spanning Tree (MST) algorithm in near-linear MPC regime

### References
1. Chapter-3 from Massively Parallel Algorithms: Connected Components and Minimum Spanning Tree
2. Lecture Slides on MPC, MST (less clear though)

## High-level Approach
- The overall strategy, as outlined in Section 3.1, is a parallelized version of Kruskal's algorithm
- Relies on a separate, $\mathcal{O}(1)$-round subroutine for computing connected components, which is detailed in Section 3.2.
- Needs sorted order edges, which can be done in `O(1)`-round with sublinear memory. (Maybe we can assume this is given)
---

## Detailed Approach

Two main parts:
1. `connected-components` subroutine (which must be built first) 
2. `MST` algorithm that parallelizes it.

### Part 1: Implement the `connected-components` Subroutine

Goal: compute a maximal forest (connected components) on a graph with total memory $\tilde{O}(n)$ in $\mathcal{O}(1)$ MPC rounds. Main steps:

1. **Edge Distribution (in O(1) MPC rounds)**
    - Given an input graph $G$, distribute all its edges so that edges incident to the same node are on the same machine. 
    - Sorting is one way to achieve this.
2. **Parallel Sketch Computation (in O(1) MPC rounds)**
    - In parallel, each machine computes a "sketch" for every vertex it holds.
    - This sketch is a data structure of size $\mathcal{O}(\log^4 n)$ bits for each vertex.
    - This sketch is built by implementing the "k-cut" finding logic, which involves:
        1.  **Random IDs:** Assigning consistent, random IDs to all edges.
        2.  **Sampling:** Marking (sampling) edges with varying probabilities $1/\hat{k}$ based on $\mathcal{O}(\log n)$ guesses for the cut size $\hat{k}$.
        3.  **Repetitions:** Repeating this $\mathcal{O}(\log n)$ times to amplify success.
        4.  **XORs:** Computing the bitwise XOR sum of the random IDs for the marked incident edges.
3. **Aggregate Sketches (in O(1) MPC rounds)**
    - All $n$ vertex sketches are sent to a single "coordinator" machine.
    - The total data, $\mathcal{O}(n \log^4 n)$, fits within the machine's $\tilde{\mathcal{O}}(n)$ memory.
4. **Compute Forest (Local Computation)**
    - The coordinator machine, now holding all sketches, simulates $\mathcal{O}(\log n)$ rounds of Borůvka's algorithm locally to find the maximal forest.
    - This step does **not** require any further MPC rounds.
    - Note: The subroutine succeeds with high probability (1 − 1/poly n) due to $\mathcal{O}(\log n)$ repetitions.
Memory per vertex = $\mathcal{O}(\log^4 n)$ bits, total memory $\approx$ O(n polylog n).

Notes:
- The sketching and aggregation are the only communications steps counted as rounds. The coordinator's local simulation is not an MPC round.
- Success probability is $1 - 1/\text{poly}(n)$ with the prescribed repetitions.

---

#### Part 2: Implement the Main `MST` Algorithm

$\mathcal{O}(1)$-round MST algorithm, which uses the subroutine from Part 1.

1. **Sort Edges (in O(1) MPC rounds)**
    - Perform a global sort on all $m$ edges of the graph $G=(V,E)$ based on their weights in ascending order.
    - Label them $e_1, e_2, ..., e_m$.

2. **Define Parallel Problems (Local Computation)**
    - Logically divide the sorted edge list into $\frac{m}{n}$ chunks: $E_1, E_2, ..., E_{m/n}$.
    - Define $\frac{m}{n}$ parallel problem instances. Problem $i$ (for $i=1...m/n$) is: "Compute the maximal forest $F'_{i-1}$ of the graph $G'_{i-1} = \{e_1, ..., e_{(i-1)n}\}$" (i.e., the union of all chunks *before* $E_i$).
    - Note: $G'_0$ is the graph with no edges, so $F'_0$ is just the set of $n$ vertices.

3. **Compute All Prefix Forests in Parallel (in O(1) MPC rounds)**
    - Assign each of the $\frac{m}{n}$ problem instances to its own set of machines.
    - **Simultaneously**, run the `connected-components` subroutine (from Part 1) for all $\frac{m}{n}$ problem instances.
    - This single, parallel MPC round computes all $\frac{m}{n}$ forests: $F'_0, F'_1, F'_2, ..., F'_{m/n - 1}$.
    - Ensure that each edge or sketch is replicated only to $\mathcal{O}(1)$ machines to respect the near-linear memory regime.

4. **Identify MST Edges in Parallel (in O(1) MPC rounds)**
    - Now, we have $\frac{m}{n}$ machines available. Assign machine $i$ the following two data sets:
        1.  Edge chunk $E_i = \{e_{(i-1)n+1}, ..., e_{in}\}$.
        2.  The corresponding pre-computed forest $F'_{i-1}$ (from Step 2.3).
    - Both $E_i$ and $F'_{i-1}$ are $\mathcal{O}(n)$ in size and fit on a single machine.
    - **In parallel**, each machine $i$ iterates through its local edges $\{u,v\} \in E_i$ and checks if $u$ and $v$ are in different connected components *within its local forest $F'_{i-1}$*.
    - If they are in different components, machine $i$ marks $\{u,v\}$ as an MST edge.

5. **Aggregate Final MST (Local Computation)**
    - Collect all the marked edges from all $\frac{m}{n}$ machines. This combined set of edges is the final Minimum Spanning Forest (MSF).
    - The aggregation of marked edges is local (no MPC round needed beyond parallel writes). The final MST is obtained by collecting all edges selected across chunks.

**Conclusion**: Implemented the algorithm in $\mathcal{O}(1)$ total MPC rounds, leveraging parallel execution to solve all prefix computations at once.


### Round accounting (summary)
- Sorting: $\mathcal{O}(1)$ rounds (assumed available).
- Sketching + aggregation for each prefix instance: constant rounds. All prefix instances run concurrently, so overall still $\mathcal{O}(1)$ global rounds.
- Local simulations at coordinators: local CPU, no extra rounds.
- Final per-chunk checks and marking: local work after prefix forests are available; no extra global rounds beyond the ones used to distribute $F'_{i-1}$.
- Total global MPC rounds: $\mathcal{O}(1)$.

### Final notes (precision)
- The notation $F'_i$ in the theory is a proof device describing the forest of the prefix $E'i=\bigcup{j\le i}E_j$. 
- The implementation never materializes all prefixes sequentially. 
- Instead it uses the constant-round sketching and aggregation primitives to produce the same prefixes' forests in parallel while keeping memory near-linear.
- The crucial engineering detail is careful replication and assignment of edges and sketches so that each prefix instance has the $\tilde{O}(n)$ memory it needs and global memory remains $\tilde{O}(n+m)$. This is why the plan emphasizes that each edge/sketch is replicated only $\mathcal{O}(1)$ times.