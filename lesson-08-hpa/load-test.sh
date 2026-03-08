#!/bin/bash

SERVICE_URL=${1:-"http://$(minikube ip):30082"}
DURATION=${2:-60}
CONCURRENCY=${3:-10}

echo "🔥 Starting load test..."
echo "   URL: $SERVICE_URL/stress?duration=2000"
echo "   Duration: ${DURATION}s"
echo "   Concurrency: $CONCURRENCY"
echo ""
echo "📊 In another terminal, run: kubectl get hpa -w"
echo ""

END=$((SECONDS + DURATION))

while [ $SECONDS -lt $END ]; do
    for i in $(seq 1 $CONCURRENCY); do
        curl -s "$SERVICE_URL/stress?duration=2000" > /dev/null &
    done
    wait
    echo "⏱️  $(($END - $SECONDS))s remaining..."
done

echo ""
echo "✅ Test finished. Wait ~5min for HPA to scale down the pods."
