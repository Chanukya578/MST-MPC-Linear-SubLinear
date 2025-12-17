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

    # --- Calculate Total Time as sum of individual parts ---
    df['Calculated_Total_Time'] = (
        df['Sketch_Compute_Time_ms'] + 
        df['Forest_Compute_Time_ms'] + 
        df['MST_Find_Time_ms']
    )

    # Set theme for high quality plots
    sns.set_theme(style="whitegrid", context="talk")
    
    # Define experiments
    experiments = {
        'Scaling_Vertices': {'x_col': 'Vertices', 'title_suffix': '(Scale Size)'},
        'Scaling_Density':  {'x_col': 'Edges',    'title_suffix': '(Fixed V=2000)'}
    }

    # Define a high contrast palette
    colors = sns.color_palette("Set1", 10) 

    # --- Plotting Helper Functions ---
    def draw_correctness(ax, data, x_col):
        sns.lineplot(
            data=data, x=x_col, y='Correctness_PassFail', 
            marker='o', color=colors[2], linewidth=3, errorbar=None, ax=ax
        )
        ax.set_ylim(-0.1, 1.1)
        ax.set_yticks([0, 0.5, 1], ['0%', '50%', '100%'])
        ax.set_ylabel('Pass Rate')

    def draw_time_combined(ax, data, x_col):
        sns.lineplot(data=data, x=x_col, y='Sketch_Compute_Time_ms', marker='o', label='Sketch', color=colors[0], errorbar=None, ax=ax)
        sns.lineplot(data=data, x=x_col, y='Forest_Compute_Time_ms', marker='s', label='Forest', color=colors[3], errorbar=None, ax=ax)
        sns.lineplot(data=data, x=x_col, y='MST_Find_Time_ms', marker='^', label='MST', color=colors[4], errorbar=None, ax=ax)
        
        # Total Line (Calculated Sum)
        sns.lineplot(
            data=data, x=x_col, y='Calculated_Total_Time', 
            marker='X', label='Total (Sum)', color='black', 
            linestyle='--', linewidth=2.5, errorbar='sd', alpha=0.8, ax=ax
        )
        ax.set_ylabel('Time (ms)')
        ax.legend()

    def draw_total_bytes(ax, data, x_col):
        sns.lineplot(
            data=data, x=x_col, y='Total_Bytes', 
            marker='o', color=colors[0], linewidth=3, errorbar='sd', ax=ax
        )
        ax.set_ylabel('Bytes Transferred')

    def draw_bytes_breakdown(ax, data, x_col):
        sns.lineplot(data=data, x=x_col, y='Sketch_Bytes', marker='o', label='Sketch Data', color=colors[0], errorbar=None, ax=ax)
        sns.lineplot(data=data, x=x_col, y='Forest_Bytes', marker='s', label='Forest Data', color=colors[3], errorbar=None, ax=ax)
        sns.lineplot(data=data, x=x_col, y='MST_Edge_Bytes', marker='^', label='MST Edges', color=colors[4], errorbar=None, ax=ax)
        ax.set_ylabel('Bytes')
        ax.legend()

    def draw_rounds(ax, data, x_col):
        sns.lineplot(data=data, x=x_col, y='Rounds_Sketch', marker='o', label='Sketch Rounds', errorbar=None, ax=ax)
        sns.lineplot(data=data, x=x_col, y='Rounds_Forest', marker='s', label='Forest Rounds', errorbar=None, ax=ax)
        sns.lineplot(data=data, x=x_col, y='Rounds_MST',    marker='^', label='MST Rounds', errorbar=None, ax=ax)
        sns.lineplot(data=data, x=x_col, y='Total_Rounds',  marker='X', linestyle='--', color='black', label='Total', errorbar=None, ax=ax)
        ax.set_ylabel('Count')
        ax.legend()

    # --- Main Loop ---
    for exp_name, config in experiments.items():
        subset = df[df['Experiment_Type'] == exp_name].sort_values(config['x_col'])
        if subset.empty:
            continue
            
        x_col = config['x_col']
        suffix = config['title_suffix']
        
        def save_fig(fig, filename):
            fig.tight_layout()
            fig.savefig(filename, dpi=300)
            print(f"Saved {filename}")
            plt.close(fig)

        # ---------------------------
        # A. Individual Plots
        # ---------------------------
        
        # 1. Correctness
        fig, ax = plt.subplots(figsize=(10, 6))
        draw_correctness(ax, subset, x_col)
        ax.set_title(f'Correctness Success Rate {suffix}')
        save_fig(fig, f"{exp_name}_Correctness.png")

        # 2. Combined Time
        fig, ax = plt.subplots(figsize=(12, 7))
        draw_time_combined(ax, subset, x_col)
        ax.set_title(f'Total Execution Time (Sum) & Breakdown {suffix}')
        save_fig(fig, f"{exp_name}_Time_Combined.png")

        # 3. Total Bytes
        fig, ax = plt.subplots(figsize=(10, 6))
        draw_total_bytes(ax, subset, x_col)
        ax.set_title(f'Total Message Complexity {suffix}')
        save_fig(fig, f"{exp_name}_Total_Bytes.png")
        
        # 4. Bytes Breakdown
        fig, ax = plt.subplots(figsize=(10, 6))
        draw_bytes_breakdown(ax, subset, x_col)
        ax.set_title(f'Data Transfer Breakdown {suffix}')
        save_fig(fig, f"{exp_name}_Bytes_Breakdown.png")

        # 5. Rounds
        fig, ax = plt.subplots(figsize=(10, 6))
        draw_rounds(ax, subset, x_col)
        ax.set_title(f'Communication Rounds by Phase {suffix}')
        save_fig(fig, f"{exp_name}_Rounds.png")

        # ---------------------------
        # B. Aggregated Summary Plot
        # ---------------------------
        
        fig, axes = plt.subplots(3, 2, figsize=(18, 20)) # 3 rows, 2 columns
        axs = axes.flatten()
        
        # Plot 1: Correctness
        draw_correctness(axs[0], subset, x_col)
        axs[0].set_title(f'Correctness {suffix}')
        
        # Plot 2: Time
        draw_time_combined(axs[1], subset, x_col)
        axs[1].set_title(f'Time Execution {suffix}')
        
        # Plot 3: Total Bytes
        draw_total_bytes(axs[2], subset, x_col)
        axs[2].set_title(f'Total Bytes {suffix}')
        
        # Plot 4: Bytes Breakdown
        draw_bytes_breakdown(axs[3], subset, x_col)
        axs[3].set_title(f'Bytes Breakdown {suffix}')
        
        # Plot 5: Rounds
        draw_rounds(axs[4], subset, x_col)
        axs[4].set_title(f'Rounds {suffix}')
        
        # Plot 6: Empty (or used for legend if needed, but legends are inside plots here)
        axs[5].axis('off') 
        
        fig.suptitle(f'Summary: {exp_name}', fontsize=24, y=0.99)
        save_fig(fig, f"{exp_name}_Summary.png")

if __name__ == "__main__":
    plot_detailed("final_results.csv")