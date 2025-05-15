#!/bin/bash

# This script is used to start the application

# Make sure bin directory exists
mkdir -p bin

# Build the simple server
echo "Building the Go server..."
go build -o bin/server ./main.go

# Run the application
echo "Starting the Go server (port 5000)..."
exec ./bin/server