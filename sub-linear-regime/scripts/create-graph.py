import random
import argparse
import sys

def generate_graph(n, m, output_file):
    max_possible_edges = n * (n - 1) // 2
    if m > max_possible_edges:
        print(f"Error: Cannot generate {m} edges for {n} nodes. Max possible is {max_possible_edges}.")
        sys.exit(1)

    print(f"Generating {m} edges for {n} nodes...")
    
    edges = set()

    while len(edges) < m:
        u = random.randint(1, n)
        v = random.randint(1, n)

        if u != v:
            edge = tuple(sorted((u, v))) 
            if edge not in edges:
                edges.add(edge)
                if len(edges) % 1000 == 0:
                    print(f"{len(edges)} edges generated...")

    weight_pool_size = max(m * 10, 1000) 
    weights = random.sample(range(1, weight_pool_size), m)

    print(f"Writing to {output_file}...")
    with open(output_file, "w") as f:
        for (u, v), w in zip(edges, weights):
            f.write(f"{u} {v} {w}\n")
    
    print("Done.")

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Generate a weighted graph with UNIQUE weights.")
    parser.add_argument("n", type=int, help="Number of nodes")
    parser.add_argument("m", type=int, help="Number of edges")
    parser.add_argument("output", type=str, help="Output file name")

    args = parser.parse_args()
    generate_graph(args.n, args.m, args.output)