#!/bin/bash

# Configuration
GO_BINARY="./mst_sublinear"
PYTHON_GEN="scripts/create-graph.py"
PYTHON_VERIFIER="scripts/kruskals.py"
RAW_RESULTS="results.csv"
FINAL_RESULTS="final_results.csv"
GRAPH_FILE="temp_graph.txt"
OUT_FILE="out.txt"
ALPHA=0.5

TRIALS=5                       # Run each config 5 times to average out randomness
V_START=1000
V_STEP=500                     # Step size (smaller = more granular)
V_END=10000

E_START=10000
E_STEP=5000
E_END=100000

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

cleanup() {
    rm -f $GO_BINARY $GRAPH_FILE $OUT_FILE
}
trap cleanup EXIT

echo -e "${YELLOW}--- Starting Sub-Linear MST Evaluation ---${NC}"

# 1. Build
echo "Building Go executable..."
cd src || exit
go build -o ../$GO_BINARY .
cd .. || exit

if [ ! -f "$GO_BINARY" ]; then
    echo -e "${RED}Build failed!${NC}"
    exit 1
fi

# 2. Prepare Output File
# Added Trial_ID to the header
echo "Timestamp,Vertices,Edges,Alpha,Total_Time_ms,Total_Bytes,Bytes_Upward,Bytes_Downward,Total_Rounds,Computed_Weight,Expected_Weight,Weight_Diff,Correctness_PassFail,Experiment_Type,Trial_ID" > $FINAL_RESULTS

# Remove raw results to avoid stale data
rm -f $RAW_RESULTS

run_experiment() {
    local V=$1
    local E=$2
    local EXP_TYPE=$3
    local TRIAL_ID=$4

    echo -ne "${CYAN}[$EXP_TYPE]${NC} V=$V E=$E (Trial $TRIAL_ID/$TRIALS) ... "

    # Generate Graph
    python3 $PYTHON_GEN $V $E $GRAPH_FILE > /dev/null
    if [ $? -ne 0 ]; then
        echo -e "${RED}Graph Gen Failed${NC}"
        return
    fi

    # Run Go Solver
    $GO_BINARY $GRAPH_FILE $OUT_FILE $ALPHA $RAW_RESULTS > /dev/null 2>&1
    if [ $? -ne 0 ]; then
        echo -e "${RED}Go Run Failed${NC}"
        return
    fi

    # Run Python Verification
    PY_OUT=$(python3 $PYTHON_VERIFIER $GRAPH_FILE 2>&1)
    
    # Extract Weights
    GO_WEIGHT=$(tail -n 1 $RAW_RESULTS | cut -d',' -f10)
    PY_WEIGHT=$(echo "$PY_OUT" | grep "weight:" | awk '{print $2}')

    if [ -z "$GO_WEIGHT" ]; then GO_WEIGHT="0"; fi
    if [ -z "$PY_WEIGHT" ]; then PY_WEIGHT="0"; fi

    # Calculate Diff
    CALC_RESULT=$(awk -v a="$GO_WEIGHT" -v b="$PY_WEIGHT" 'BEGIN { 
        diff = a - b; 
        if (diff < 0) diff = -diff; 
        status = (diff < 0.01) ? 1 : 0; 
        printf "%.4f %d", diff, status 
    }')
    
    WEIGHT_DIFF=$(echo "$CALC_RESULT" | awk '{print $1}')
    STATUS=$(echo "$CALC_RESULT" | awk '{print $2}')

    if [ "$STATUS" -eq "1" ]; then
        echo -e "${GREEN}PASS${NC}"
    else
        echo -e "${RED}FAIL${NC} (Go:$GO_WEIGHT Py:$PY_WEIGHT Diff:$WEIGHT_DIFF)"
    fi

    # Update CSV with Verification Data
    BASE_DATA=$(tail -n 1 $RAW_RESULTS | cut -d',' -f1-9)
    
    # Append: Computed, Expected, Diff, PassFail, ExpType, Trial_ID
    echo "$BASE_DATA,$GO_WEIGHT,$PY_WEIGHT,$WEIGHT_DIFF,$STATUS,$EXP_TYPE,$TRIAL_ID" >> $FINAL_RESULTS
}

# --- EXPERIMENT 1: Scaling Vertices (Fixed Density E ~ 5V) ---
echo -e "\n${YELLOW}=== Experiment 1: Scaling Size (Vertices) ===${NC}"

# Using `seq` for finer steps
for v in $(seq $V_START $V_STEP $V_END); do
    e=$((v * 5))
    
    # Inner loop for Multiple Trials per configuration
    for t in $(seq 1 $TRIALS); do
        run_experiment $v $e "Scaling_Vertices" $t
    done
done

# --- EXPERIMENT 2: Scaling Density (Fixed Vertices V=2000) ---
echo -e "\n${YELLOW}=== Experiment 2: Scaling Density (Edges) ===${NC}"
V_FIXED=2000

for e in $(seq $E_START $E_STEP $E_END); do
    # Inner loop for Multiple Trials per configuration
    for t in $(seq 1 $TRIALS); do
        run_experiment $V_FIXED $e "Scaling_Density" $t
    done
done

echo -e "\n${GREEN}All experiments finished.${NC}"
echo -e "Combined data saved to: ${YELLOW}$FINAL_RESULTS${NC}"
echo -e "Note: When plotting, group by Vertices/Edges and calculate the Mean of Total_Time_ms to smooth out random variations."