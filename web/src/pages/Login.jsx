import React, { useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { login, register } from "../api.js";

export default function Login() {
  const navigate = useNavigate();
  const location = useLocation();
  const [mode, setMode] = useState("login");
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const from = location.state?.from?.pathname || "/app";

  async function handleSubmit(event) {
    event.preventDefault();
    setError("");
    setLoading(true);
    try {
      if (mode === "login") {
        await login(username, password);
      } else {
        await register(username, password);
      }
      navigate(from, { replace: true });
    } catch (err) {
      setError(err.message || "Something went wrong");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="login-shell">
      <div className="card login-card">
        <div className="hero">
          <span className="badge">CBF Journal</span>
          <h1 className="hero-title">Capture the best three moments of your day.</h1>
          <p>Log in to collect daily wins and generate a monthly wrapped story.</p>
        </div>

        <div style={{ display: "flex", gap: 8, marginTop: 20 }}>
          <button
            className={`button ${mode === "login" ? "" : "secondary"}`}
            type="button"
            onClick={() => setMode("login")}
          >
            Log in
          </button>
          <button
            className={`button ${mode === "register" ? "" : "secondary"}`}
            type="button"
            onClick={() => setMode("register")}
          >
            Create account
          </button>
        </div>

        <form onSubmit={handleSubmit} style={{ marginTop: 24, display: "grid", gap: 16 }}>
          <label>
            <span className="muted">Email</span>
            <input
              className="input"
              type="email"
              value={username}
              onChange={(event) => setUsername(event.target.value)}
              placeholder="you@domain.com"
              required
            />
          </label>

          <label>
            <span className="muted">Password</span>
            <input
              className="input"
              type="password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              placeholder="••••••••"
              required
            />
          </label>

          {error && <div className="toast">{error}</div>}

          <button className="button" type="submit" disabled={loading}>
            {loading ? "Working..." : mode === "login" ? "Log in" : "Create account"}
          </button>
          <p className="muted">Passkey support is planned, email + password works now.</p>
        </form>
      </div>
    </div>
  );
}
