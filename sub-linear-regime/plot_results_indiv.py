import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns
import os

def plot_detailed_and_aggregated(csv_file):
    if not os.path.exists(csv_file):
        print(f"Error: {csv_file} not found.")
        return

    df = pd.read_csv(csv_file)
    
    # 1. Ensure numeric types
    cols_to_convert = [
        'Vertices', 'Edges', 'Alpha', 'Total_Time_ms', 
        'Total_Bytes', 'Bytes_Upward', 'Bytes_Downward', 
        'Total_Rounds', 'Computed_Weight', 'Expected_Weight', 
        'Weight_Diff', 'Correctness_PassFail'
    ]
    for col in cols_to_convert:
        if col in df.columns:
            df[col] = pd.to_numeric(df[col], errors='coerce').fillna(0)

    # 2. FIX: Round Vertices/Edges to grouping bins
    if 'Vertices' in df.columns:
        df['Vertices'] = (df['Vertices'] / 50).round() * 50
    if 'Edges' in df.columns:
        df['Edges'] = (df['Edges'] / 50).round() * 50

    # Set theme
    sns.set_theme(style="whitegrid", context="talk")
    colors = sns.color_palette("Set1", 10)

    experiments = {
        'Scaling_Vertices': {'x_col': 'Vertices', 'title_suffix': '(Scale Size)'},
        'Scaling_Density':  {'x_col': 'Edges',    'title_suffix': '(Fixed V=2000)'}
    }

    # --- Generate Aggregated Plots ---
    print("Generating aggregated plots...")
    for exp_name, config in experiments.items():
        subset = df[df['Experiment_Type'] == exp_name].sort_values(config['x_col'])
        if subset.empty:
            continue
            
        x_col = config['x_col']
        suffix = config['title_suffix']
        
        # Create a figure with 2x2 subplots
        fig, axes = plt.subplots(2, 2, figsize=(18, 12))
        fig.suptitle(f'Aggregated View: {exp_name} {suffix}', fontsize=20, weight='bold')

        # Subplot 1: Total Execution Time
        sns.lineplot(
            data=subset, x=x_col, y='Total_Time_ms', 
            marker='o', color=colors[1], label='Total Time', 
            errorbar='sd', linewidth=2, ax=axes[0, 0]
        )
        axes[0, 0].set_title('Total Execution Time')
        axes[0, 0].set_ylabel('Time (ms)')
        axes[0, 0].legend()

        # Subplot 2: Communication Complexity
        sns.lineplot(
            data=subset, x=x_col, y='Total_Bytes', 
            marker='o', label='Total', color=colors[0], 
            errorbar='sd', linewidth=2, ax=axes[0, 1]
        )
        sns.lineplot(
            data=subset, x=x_col, y='Bytes_Upward', 
            marker='X', label='Upward', color=colors[2], 
            linestyle='--', errorbar='sd', ax=axes[0, 1]
        )
        sns.lineplot(
            data=subset, x=x_col, y='Bytes_Downward', 
            marker='^', label='Downward', color=colors[3], 
            linestyle=':', errorbar='sd', ax=axes[0, 1]
        )
        axes[0, 1].set_title('Communication Complexity')
        axes[0, 1].set_ylabel('Bytes Transferred')
        axes[0, 1].legend()

        # Subplot 3: Round Complexity
        sns.lineplot(
            data=subset, x=x_col, y='Total_Rounds', 
            marker='s', color=colors[4], linewidth=2, errorbar='sd', ax=axes[1, 0]
        )
        axes[1, 0].set_title('Logical Rounds (Phases)')
        axes[1, 0].set_ylabel('Max Phase Reached')

        # Subplot 4: Correctness Success Rate
        sns.lineplot(
            data=subset, x=x_col, y='Correctness_PassFail', 
            marker='o', color=colors[8], linewidth=2, errorbar=None, ax=axes[1, 1]
        )
        axes[1, 1].set_title('Correctness Success Rate')
        axes[1, 1].set_ylim(-0.1, 1.1)
        axes[1, 1].set_yticks([0, 0.5, 1])
        axes[1, 1].set_yticklabels(['0%', '50%', '100%'])
        axes[1, 1].set_ylabel('Pass Rate')
        axes[1, 1].axhline(1.0, color='gray', linestyle='--', alpha=0.5)

        # Layout adjustment and saving
        plt.tight_layout(rect=[0, 0.03, 1, 0.95])
        filename = f"aggregated_{exp_name}.png"
        plt.savefig(filename, dpi=300)
        print(f"Saved {filename}")
        plt.close()

if __name__ == "__main__":
    plot_detailed_and_aggregated("final_results.csv")