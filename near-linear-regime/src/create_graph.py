import random
import argparse
import sys

def generate_graph(num_vertices, num_edges, output_file):
    """
        Generates a random graph with UNIQUE edge weights.
    """
    # Validation
    if num_vertices < 2:
        print("Error: Need at least 2 vertices.")
        return

    # Max edges in a simple undirected graph is V*(V-1)/2
    max_edges = (num_vertices * (num_vertices - 1)) // 2
    if num_edges > max_edges:
        print(f"Error: Too many edges requested. Max possible for {num_vertices} vertices is {max_edges}.")
        return

    print(f"Generating graph with {num_vertices} vertices and {num_edges} edges...")

    try:
        with open(output_file, 'w') as f:
            # Write header line
            f.write(f"{num_vertices} {num_edges}\n")
            
            print("Generating unique weights...")
            unique_weights = random.sample(range(1, num_edges * 10 + 1), num_edges)
            
            used_edges = set()
            edge_count = 0
            
            # --- Random Edge Generation ---
            while edge_count < num_edges:
                u = random.randint(1, num_vertices)
                v = random.randint(1, num_vertices)
                
                # No self-loops
                if u == v:
                    continue
                
                # Sort pair to ensure undirected uniqueness (u, v) == (v, u)
                edge_key = tuple(sorted((u, v)))
                
                # Check if edge already exists (No multi-edges)
                if edge_key in used_edges:
                    continue
                
                # Add valid new edge
                used_edges.add(edge_key)
                weight = unique_weights[edge_count]
                
                f.write(f"{u} {v} {weight}\n")
                edge_count += 1

        print(f"Successfully generated {edge_count} edges with distinct weights in '{output_file}'.")

    except IOError as e:
        print(f"Error writing to file: {e}")

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Random Graph Generator (Unique Weights, No Connectivity)")
    parser.add_argument('-v', '--vertices', type=int, required=True, help="Number of vertices")
    parser.add_argument('-e', '--edges', type=int, required=True, help="Number of edges")
    parser.add_argument('-o', '--output', type=str, required=True, help="Output file name")
    
    if len(sys.argv) == 1:
        parser.print_help(sys.stderr)
        sys.exit(1)
        
    args = parser.parse_args()
    generate_graph(args.vertices, args.edges, args.output)