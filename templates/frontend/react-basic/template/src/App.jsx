import { useState, useEffect } from 'react';
import './App.css';

function App() {
  const [apiStatus, setApiStatus] = useState(null);

  useEffect(() => {
    fetch('/api')
      .then((res) => res.json())
      .then((data) => setApiStatus(data.message))
      .catch(() => setApiStatus('Backend not reached'));
  }, []);

  return (
    <div className="app">
      <h1>__PROJECT_NAME__</h1>
      <p>Basic React frontend.</p>
      <p>API: {apiStatus ?? '…'}</p>
    </div>
  );
}

export default App;
