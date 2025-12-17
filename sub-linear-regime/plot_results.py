import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns
import os

def plot_detailed(csv_file):
    if not os.path.exists(csv_file):
        print(f"Error: {csv_file} not found.")
        return

    df = pd.read_csv(csv_file)
    
    # Ensure numeric types
    cols_to_convert = [
        'Vertices', 'Edges', 'Alpha', 'Total_Time_ms', 
        'Total_Bytes', 'Bytes_Upward', 'Bytes_Downward', 
        'Total_Rounds', 'Computed_Weight', 'Expected_Weight', 
        'Weight_Diff', 'Correctness_PassFail'
    ]
    for col in cols_to_convert:
        if col in df.columns:
            df[col] = pd.to_numeric(df[col], errors='coerce').fillna(0)

    # Set Seaborn theme
    sns.set_theme(style="whitegrid")

    # Define the two experiments
    # Note: Updated title_suffix for Scaling_Density to match new shell script (V=2000)
    experiments = {
        'Scaling_Vertices': {'x_col': 'Vertices', 'title_suffix': '(Scale Size)'},
        'Scaling_Density':  {'x_col': 'Edges',    'title_suffix': '(Fixed V=2000)'}
    }

    for exp_name, config in experiments.items():
        subset = df[df['Experiment_Type'] == exp_name].sort_values(config['x_col'])
        if subset.empty:
            print(f"No data found for {exp_name}, skipping...")
            continue
            
        x_col = config['x_col']
        suffix = config['title_suffix']
        
        # Create a figure with 2x2 subplots
        fig, axes = plt.subplots(2, 2, figsize=(16, 12))
        fig.suptitle(f'Sub-Linear Regime Analysis: {exp_name} {suffix}\n(Aggregated over multiple trials)', fontsize=18)

        # 1. Total Time (Mean + Confidence Interval)
        sns.lineplot(
            ax=axes[0, 0], data=subset, x=x_col, y='Total_Time_ms', 
            marker='o', color='purple', linewidth=2, errorbar='sd'
        )
        axes[0, 0].set_title('Total Execution Time (Mean ± Std Dev)')
        axes[0, 0].set_ylabel('Time (ms)')

        # 2. Communication Complexity (Bytes)
        # We plot 3 separate lines using seaborn to get aggregation for each metric
        sns.lineplot(ax=axes[0, 1], data=subset, x=x_col, y='Total_Bytes', 
                     marker='o', label='Total', color='red')
        sns.lineplot(ax=axes[0, 1], data=subset, x=x_col, y='Bytes_Upward', 
                     marker='x', label='Upward', color='orange', linestyle='--')
        sns.lineplot(ax=axes[0, 1], data=subset, x=x_col, y='Bytes_Downward', 
                     marker='^', label='Downward', color='blue', linestyle='--')
        
        axes[0, 1].set_title('Communication Complexity (Bytes)')
        axes[0, 1].set_ylabel('Bytes Transferred')
        axes[0, 1].legend()

        # 3. Round Complexity
        sns.lineplot(
            ax=axes[1, 0], data=subset, x=x_col, y='Total_Rounds', 
            marker='s', color='black', linewidth=2
        )
        axes[1, 0].set_title('Logical Rounds (Phases)')
        axes[1, 0].set_ylabel('Max Phase Reached')

        # 4. Correctness (Success Rate)
        # Since Correctness is 0 or 1, the Mean represents the "Success Rate" (0.8 = 80% pass)
        sns.lineplot(
            ax=axes[1, 1], data=subset, x=x_col, y='Correctness_PassFail', 
            marker='o', color='green', linewidth=2, errorbar=None
        )
        axes[1, 1].set_title('Correctness Success Rate')
        axes[1, 1].set_ylabel('Pass Rate (1.0 = 100%)')
        axes[1, 1].set_ylim(-0.1, 1.1)
        axes[1, 1].axhline(1.0, color='gray', linestyle='--', alpha=0.5) # Reference line

        plt.tight_layout(rect=[0, 0.03, 1, 0.95])
        filename = f'sublinear_analysis_{exp_name}.png'
        plt.savefig(filename)
        print(f"Graph saved to {filename}")
        plt.close()

if __name__ == "__main__":
    plot_detailed("final_results.csv")