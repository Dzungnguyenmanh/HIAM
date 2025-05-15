from flask import Flask, jsonify

app = Flask(__name__)

@app.route('/')
def home():
    return jsonify({
        "status": "ok",
        "message": "User Management System - Go Application",
        "info": "The main Go application server should be running. This is just a placeholder for the workflow."
    })

@app.route('/api/health')
def health():
    return jsonify({
        "status": "ok",
        "message": "Flask application is running. The Go server should be accessed directly."
    })

# This is needed to make gunicorn happy, but our actual application is running in Go
if __name__ == '__main__':
    app.run(host='0.0.0.0', port=5000)