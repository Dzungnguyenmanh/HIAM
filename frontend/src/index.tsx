import React from 'react';
import ReactDOM from 'react-dom/client';
import './index.css';
import App from './App';
import reportWebVitals from './reportWebVitals';

// Import Bootstrap CSS theme with Replit dark theme
import 'https://cdn.replit.com/agent/bootstrap-agent-dark-theme.min.css';

// Initialize application
const root = ReactDOM.createRoot(
  document.getElementById('root') as HTMLElement
);

// Enable React Strict Mode for development
root.render(
  <React.StrictMode>
    <App />
  </React.StrictMode>
);

// If you want to start measuring performance in your app, pass a function
// to log results (for example: reportWebVitals(console.log))
// or send to an analytics endpoint. Learn more: https://bit.ly/CRA-vitals
reportWebVitals();