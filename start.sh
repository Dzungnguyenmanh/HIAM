#!/bin/bash

# This script is used to start the application

# Make sure bin directory exists
mkdir -p bin

# Build the simple server
echo "Building the simple server..."
go build -o bin/server ./main.go

# Run the application
echo "Starting the simple server (port 5000)..."
./bin/server