import { useState, useEffect } from 'react';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:__BACKEND_PORT__';

function Home() {
  const [status, setStatus] = useState<string>('Checking...');

  useEffect(() => {
    fetch(`${API_URL}/health`)
      .then(res => res.json())
      .then((data: { status?: string }) => setStatus(data.status || 'ok'))
      .catch(() => setStatus('Backend not available'));
  }, []);

  return (
    <div>
      <h2>Welcome to __PROJECT_NAME__</h2>
      <p>This is a boilerplate project created with create-boiler-plate.</p>
      
      <div style={{ marginTop: '2rem' }}>
        <h3>Backend Status</h3>
        <p>Status: <strong>{status}</strong></p>
      </div>
      
      <div style={{ marginTop: '2rem' }}>
        <h3>Get Started</h3>
        <ul style={{ marginLeft: '1.5rem', marginTop: '0.5rem' }}>
          <li>Edit <code>src/App.tsx</code> to modify this page</li>
          <li>Check the <code>README.md</code> for setup instructions</li>
          <li>Start building your application!</li>
        </ul>
      </div>
    </div>
  );
}

export default Home;
