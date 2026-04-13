#!/bin/bash

URL="http://localhost:8080/api/v1/auth/login"

for i in {1..100000}
do
  curl -s -X POST "$URL" \
    -H "Content-Type: application/json" \
    -d '{"email":"aichkaxxx2007@gmail.com","password":"12345678"}' > /dev/null &
done

wait

echo "All requests sent"