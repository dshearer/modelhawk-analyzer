import { useState } from 'react';
import { startRegistration, startAuthentication } from '@simplewebauthn/browser';
import { auth } from './api';
import { useAuth } from './AuthContext';

export default function LoginPage() {
  const { status, refresh } = useAuth();
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const handleRegister = async () => {
    setError('');
    setBusy(true);
    try {
      const options = await auth.registerBegin();
      const result = await startRegistration({ optionsJSON: options as any });
      await auth.registerFinish(result);
      await refresh();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'Registration failed');
    } finally {
      setBusy(false);
    }
  };

  const handleLogin = async () => {
    setError('');
    setBusy(true);
    try {
      const options = await auth.loginBegin();
      const result = await startAuthentication({ optionsJSON: options as any });
      await auth.loginFinish(result);
      await refresh();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'Login failed');
    } finally {
      setBusy(false);
    }
  };

  const needsSetup = status && !status.registered;

  return (
    <div className="login-page">
      <div className="login-card">
        <h1>ModelHawk</h1>
        <p className="subtitle">Database Browser</p>

        {error && <div className="error-banner">{error}</div>}

        {needsSetup ? (
          <>
            <p>Welcome! Set up your passkey to get started.</p>
            <button onClick={handleRegister} disabled={busy} className="btn btn-primary">
              {busy ? 'Setting up…' : 'Register Passkey'}
            </button>
          </>
        ) : (
          <button onClick={handleLogin} disabled={busy} className="btn btn-primary">
            {busy ? 'Authenticating…' : 'Sign in with Passkey'}
          </button>
        )}
      </div>
    </div>
  );
}
