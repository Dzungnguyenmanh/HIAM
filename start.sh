#!/bin/bash

# This script is used to start the application

# Build the application
echo "Building the application..."
go build -o bin/app ./cmd/app/main.go

# Run the application
echo "Starting the application..."
./bin/app