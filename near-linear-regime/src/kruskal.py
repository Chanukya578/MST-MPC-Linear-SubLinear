import argparse
import sys

class DSU:
    def __init__(self, n):
        self.parent = {}
    
    def find(self, i):
        if i not in self.parent:
            self.parent[i] = i
            return i
            
        if self.parent[i] == i:
            return i
        
        self.parent[i] = self.find(self.parent[i])
        return self.parent[i]

    def union(self, i, j):
        root_i = self.find(i)
        root_j = self.find(j)
        
        if root_i != root_j:
            self.parent[root_i] = root_j
            return True
        return False

def verify_mst(input_file):
    print(f"Verifying MST for '{input_file}' using standard Kruskal's...")
    
    edges = []
    num_vertices = 0
    
    try:
        with open(input_file, 'r') as f:
            # Read header
            header = f.readline().split()
            if not header:
                print("Error: File is empty.")
                return
                
            num_vertices = int(header[0])
            print(f"Found {num_vertices} vertices from header.")

            # Read all edges
            for line in f:
                parts = line.split()
                if len(parts) == 3:
                    u, v, weight = int(parts[0]), int(parts[1]), float(parts[2])
                    edges.append((weight, u, v))
                    
    except IOError as e:
        print(f"Error reading file: {e}")
        return
    except (IndexError, ValueError) as e:
        print(f"Error parsing file line: {line}. Error: {e}")
        return

    edges.sort()
    
    dsu = DSU(num_vertices)
    total_weight = 0.0
    mst_edge_count = 0
    
    for weight, u, v in edges:
        if dsu.union(u, v):
            total_weight += weight
            mst_edge_count += 1
            
    print("\n--- Python Kruskal's Verifier Result ---")
    print(f"Found {mst_edge_count} edges in the MSF.")
    print(f"Total MSF Weight: {total_weight:.2f}")

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="MST Verifier using Kruskal's")
    parser.add_argument('input_file', type=str, help="Graph file to process (e.g., graph.txt)")
    
    if len(sys.argv) < 2:
        parser.print_help(sys.stderr)
        sys.exit(1)
        
    args = parser.parse_args()
    verify_mst(args.input_file)