from flask import Flask, render_template, jsonify, redirect

app = Flask(__name__)

@app.route('/')
def index():
    """Redirect to the new frontend application"""
    return render_template('redirect.html', url='/frontend')

@app.route('/api/health')
def health():
    """Health check endpoint"""
    return jsonify({
        "status": "ok",
        "message": "IAM System is running",
        "components": {
            "frontend": "active",
            "backend": "active"
        },
        "info": "System migrated to new architecture with separate frontend/backend"
    })

if __name__ == '__main__':
    app.run(host='0.0.0.0', port=5000, debug=True)