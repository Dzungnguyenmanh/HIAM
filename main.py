from flask import Flask, jsonify

app = Flask(__name__)

@app.route('/')
def home():
    return jsonify({
        "status": "ok",
        "message": "User Management System - Go Application",
        "info": "This is a placeholder for the Go application that contains our unit tests and performance optimization infrastructure.",
        "tests": [
            "Unit Tests: domain/usecase/test/",
            "MFA Tests: infrastructure/auth/mfa/test/",
            "API Handler Tests: api/handler/test/",
            "Performance Benchmarks: pkg/benchmark/"
        ]
    })

@app.route('/api/health')
def health():
    return jsonify({
        "status": "ok",
        "service": "User Management System",
        "version": "1.0.0",
        "components": {
            "auth": "running",
            "user": "running",
            "roles": "running",
            "mfa": "running"
        }
    })