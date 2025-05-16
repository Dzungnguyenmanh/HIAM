from flask import Flask, render_template, jsonify
import datetime

app = Flask(__name__)

# Add a context processor to provide current year for templates
@app.context_processor
def inject_now():
    return {'now': datetime.datetime.now()}

@app.route('/')
def index():
    return render_template('dashboard_new.html')

@app.route('/dashboard')
def dashboard():
    return render_template('dashboard_new.html')

@app.route('/users')
def users():
    return render_template('users.html')

@app.route('/roles')
def roles():
    return render_template('roles.html')

@app.route('/mfa')
def mfa():
    return render_template('mfa.html')

@app.route('/api/health')
def health():
    return jsonify({
        "status": "ok",
        "message": "IAM System is running",
        "components": {
            "auth": "running",
            "user": "running",
            "roles": "running",
            "mfa": "running"
        }
    })

if __name__ == '__main__':
    app.run(host='0.0.0.0', port=5000, debug=True)