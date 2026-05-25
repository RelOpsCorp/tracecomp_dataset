#!/bin/bash

JAEGER_ADDR=localhost:12349
SERVICE=$1
OP=$2
TRACES_ROOT=$3
CONFIG=$4
DOWNLOAD_DIR=$TRACES_ROOT/$2/$4

echo "Making output directory $DOWNLOAD_DIR"
mkdir -p $DOWNLOAD_DIR

echo "Downloading traces to $DOWNLOAD_DIR"

url="http://localhost:12349/api/traces?service=${SERVICE}&lookback=1h&prettyPrint=true&limit=10000&operation=${OP}"
echo "curl -s $url -o tmp.json"
curl -s $url -o tmp.json

echo "Splitting into individual traces"
python scripts/trace_splitter.py tmp.json $DOWNLOAD_DIR
rm tmp.json