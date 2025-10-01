#!/bin/bash
if [ -z "$1" ]; then
  read -p "🔑 Masukkan Key (default=user1): " KEY
  KEY=${KEY:-user1}
else
  KEY=$1
fi

if [ -z "$2" ]; then
  read -p "💬 Masukkan Value (default='Hello from producer script!'): " VALUE
  VALUE=${VALUE:-"Hello from producer script!"}
else
  VALUE=$2
fi

echo "[SENDING MESSAGE]... (key=$KEY, value=$VALUE)"
go run cmd/main.go -mode=producer -key="$KEY" -value="$VALUE"
