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
        'Vertices', 'Edges', 'Total_Time_ms', 
        'Sketch_Compute_Time_ms', 'Forest_Compute_Time_ms', 'MST_Find_Time_ms',
        'Sketch_Bytes', 'Forest_Bytes', 'MST_Edge_Bytes', 'Total_Bytes',
        'Rounds_Sketch', 'Rounds_Forest', 'Rounds_MST', 'Total_Rounds',
        'Computed_Weight', 'Expected_Weight', 'Weight_Diff',
        'Correctness_PassFail'
    ]
    for col in cols_to_convert:
        if col in df.columns:
            df[col] = pd.to_numeric(df[col], errors='coerce').fillna(0)

    # Set theme
    sns.set_theme(style="whitegrid")

    # Define the two experiments
    experiments = {
        'Scaling_Vertices': {'x_col': 'Vertices', 'title_suffix': '(Scale Size)'},
        'Scaling_Density':  {'x_col': 'Edges',    'title_suffix': '(Fixed V=2000)'}
    }

    for exp_name, config in experiments.items():
        subset = df[df['Experiment_Type'] == exp_name].sort_values(config['x_col'])
        if subset.empty:
            continue
            
        x_col = config['x_col']
        suffix = config['title_suffix']
        
        # Create a figure with 3x2 subplots
        fig, axes = plt.subplots(3, 2, figsize=(18, 16))
        fig.suptitle(f'Detailed Analysis: {exp_name} {suffix}\n(Aggregated over multiple trials)', fontsize=20)

        # 1. Correctness Success Rate
        sns.lineplot(
            ax=axes[0, 0], data=subset, x=x_col, y='Correctness_PassFail', 
            marker='o', color='green', linewidth=2, errorbar=None
        )
        axes[0, 0].set_title('Correctness Success Rate')
        axes[0, 0].set_ylim(-0.1, 1.1)
        axes[0, 0].set_yticks([0, 1])
        axes[0, 0].set_yticklabels(['Fail', 'Pass'])
        axes[0, 0].set_ylabel('Pass Rate (1.0 = 100%)')

        # 2. Total Time (Mean + Std Dev)
        sns.lineplot(
            ax=axes[0, 1], data=subset, x=x_col, y='Total_Time_ms', 
            marker='o', color='purple', label='Total Time', errorbar='sd'
        )
        axes[0, 1].set_title('Total Execution Time (Mean ± Std Dev)')
        axes[0, 1].set_ylabel('Time (ms)')

        # 3. Time Breakdown (Stacked concept, plotted as lines)
        # Note: We plot separate lines; seaborn aggregates trials automatically
        sns.lineplot(ax=axes[1, 0], data=subset, x=x_col, y='Sketch_Compute_Time_ms', marker='o', label='Sketch', color='#a6cee3', errorbar=None)
        sns.lineplot(ax=axes[1, 0], data=subset, x=x_col, y='Forest_Compute_Time_ms', marker='x', label='Forest', color='#1f78b4', errorbar=None)
        sns.lineplot(ax=axes[1, 0], data=subset, x=x_col, y='MST_Find_Time_ms', marker='^', label='MST', color='#b2df8a', errorbar=None)
        
        axes[1, 0].set_title('Time Breakdown by Phase (Mean)')
        axes[1, 0].set_ylabel('Time (ms)')
        axes[1, 0].legend(loc='upper left')

        # 4. Message Complexity (Total Bytes)
        sns.lineplot(
            ax=axes[1, 1], data=subset, x=x_col, y='Total_Bytes', 
            marker='o', color='red', errorbar='sd'
        )
        axes[1, 1].set_title('Total Message Complexity (Bytes)')
        axes[1, 1].set_ylabel('Bytes Transferred')
        
        # 5. Message Breakdown (Bytes)
        sns.lineplot(ax=axes[2, 0], data=subset, x=x_col, y='Sketch_Bytes', marker='o', label='Sketch Data', color='#fb9a99', errorbar=None)
        sns.lineplot(ax=axes[2, 0], data=subset, x=x_col, y='Forest_Bytes', marker='x', label='Forest Data', color='#e31a1c', errorbar=None)
        sns.lineplot(ax=axes[2, 0], data=subset, x=x_col, y='MST_Edge_Bytes', marker='^', label='MST Edges', color='#fdbf6f', errorbar=None)
        
        axes[2, 0].set_title('Data Transfer Breakdown (Mean)')
        axes[2, 0].set_ylabel('Bytes')
        axes[2, 0].legend(loc='upper left')

        # 6. Rounds Breakdown
        # Using ci=None to keep the chart clean if variance is low
        sns.lineplot(ax=axes[2, 1], data=subset, x=x_col, y='Rounds_Sketch', marker='.', label='Sketch Rounds', errorbar=None)
        sns.lineplot(ax=axes[2, 1], data=subset, x=x_col, y='Rounds_Forest', marker='.', label='Forest Rounds', errorbar=None)
        sns.lineplot(ax=axes[2, 1], data=subset, x=x_col, y='Rounds_MST',    marker='.', label='MST Rounds', errorbar=None)
        sns.lineplot(ax=axes[2, 1], data=subset, x=x_col, y='Total_Rounds',  marker='x', linestyle='--', color='black', label='Total', errorbar=None)
        
        axes[2, 1].set_title('Communication Rounds by Phase')
        axes[2, 1].set_ylabel('Count')
        axes[2, 1].legend()

        plt.tight_layout(rect=[0, 0.03, 1, 0.95])
        filename = f'analysis_{exp_name}.png'
        plt.savefig(filename)
        print(f"Graph saved to {filename}")
        plt.close()

if __name__ == "__main__":
    plot_detailed("final_results.csv")