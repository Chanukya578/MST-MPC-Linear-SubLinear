# a temporary testing script

echo "creating a large graph"
python3 scripts/create-graph.py 145 10000 data/graph.txt

echo && echo "getting gt mst details"
python3 scripts/kruskals.py data/graph.txt

sleep 10

echo && echo "getting distributed mst results"
cd src || exit
go run ./*.go ../data/graph.txt out.txt 0.5
[ -f out.txt ] && rm out.txt
cd - || exit
