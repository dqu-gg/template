import { useEffect, useState } from 'react';

type HealthResponse = { status: string; timestamp: string };
type ApiState = { data: HealthResponse | null; error: string | null };

export default function App() {
  const [{ data, error }, setState] = useState<ApiState>({ data: null, error: null });

  useEffect(() => {
    fetch('/api/health')
      .then((r) => {
        if (!r.ok) throw new Error(`HTTP ${r.status}`);
        return r.json() as Promise<HealthResponse>;
      })
      .then((data) => setState({ data, error: null }))
      .catch((e: unknown) =>
        setState({ data: null, error: e instanceof Error ? e.message : 'Unknown error' }),
      );
  }, []);

  return (
    <main style={{ fontFamily: 'sans-serif', maxWidth: 480, margin: '4rem auto', padding: '0 1rem' }}>
      <h1>Template App</h1>
      <section>
        <h2>API Health</h2>
        {error != null ? (
          <p style={{ color: 'crimson' }}>Error: {error}</p>
        ) : data != null ? (
          <p style={{ color: 'green' }}>
            Status: {data.status} &mdash; {new Date(data.timestamp).toLocaleString()}
          </p>
        ) : (
          <p style={{ color: 'gray' }}>Checking…</p>
        )}
      </section>
    </main>
  );
}
