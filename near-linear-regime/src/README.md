## Resources
1. Go Connected Components and MST Implementation: [gemini chat](https://gemini.google.com/share/6bdaff1d8ee6)
2. Confusion regarding Vertex-partitioning vs. Edge Chunking (correctness? O(1)-round complexity for both?) [gemini chat](https://gemini.google.com/share/3f19b621ea92)
3. Clarifications about re-distribution of edges [correct-algo-gemini](https://gemini.google.com/share/78d8064f349b)

## Steps to run and test

1. **Generate a graph**:
    ```bash
    python3 create_graph.py -v 1000 -e 5000 -o graph.txt
    ```

2. **Run MST (go) algo on it**:
    ```bash
    go run . graph.txt
    ```
3. **Run the Python verifier on it**:
    ```bash
    python3 kruskal.py graph.txt
    ```

