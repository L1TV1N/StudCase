#!/usr/bin/env bash
echo "1) Create webhook request"
curl -s -X POST http://localhost:3000/webhook -H "Content-Type: application/json" -d '{"user_id":"demo_student","message":"заявка: Справка|Демо заявка V4"}' | jq .
sleep 1
echo
echo "2) List student requests"
curl -s "http://localhost:3000/api/requests?user_id=demo_student" | jq .
echo
echo "3) List admin requests"
curl -s "http://localhost:3000/api/admin/requests" | jq .
