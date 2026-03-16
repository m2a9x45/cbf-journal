import React, { useEffect, useMemo, useState } from "react";
import { createEntry, createStory, fetchMe, listEntries, clearToken } from "../api.js";
import { useNavigate } from "react-router-dom";

function formatDate(value) {
  const date = new Date(value);
  return date.toLocaleDateString(undefined, {
    year: "numeric",
    month: "short",
    day: "numeric"
  });
}

export default function AppHome() {
  const navigate = useNavigate();
  const [user, setUser] = useState(null);
  const [entries, setEntries] = useState([]);
  const [moments, setMoments] = useState(["", "", ""]);
  const [note, setNote] = useState("");
  const [month, setMonth] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [storyError, setStoryError] = useState("");

  const currentMonth = useMemo(() => {
    const now = new Date();
    return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, "0")}`;
  }, []);

  useEffect(() => {
    setMonth(currentMonth);
  }, [currentMonth]);

  useEffect(() => {
    async function load() {
      try {
        const [me, list] = await Promise.all([fetchMe(), listEntries()]);
        setUser(me);
        setEntries(list.entries || []);
      } catch (err) {
        setError(err.message || "Failed to load dashboard");
      }
    }
    load();
  }, []);

  function updateMoment(index, value) {
    setMoments((prev) => prev.map((item, idx) => (idx === index ? value : item)));
  }

  async function handleCreate(event) {
    event.preventDefault();
    setError("");
    setLoading(true);
    try {
      await createEntry(moments, note);
      const list = await listEntries();
      setEntries(list.entries || []);
      setMoments(["", "", ""]);
      setNote("");
    } catch (err) {
      setError(err.message || "Failed to create entry");
    } finally {
      setLoading(false);
    }
  }

  async function handleCreateStory() {
    setStoryError("");
    try {
      const story = await createStory(month);
      navigate(`/story/${story.id}`);
    } catch (err) {
      setStoryError(err.message || "Failed to create story");
    }
  }

  function handleLogout() {
    clearToken();
    navigate("/login");
  }

  return (
    <main>
      <div className="header">
        <div>
          <span className="badge">Monthly Wrapped</span>
          <h1>Welcome back{user ? `, ${user.username}` : ""}.</h1>
          <p>Capture three moments a day, then replay them in a monthly story.</p>
        </div>
        <button className="button ghost" type="button" onClick={handleLogout}>
          Log out
        </button>
      </div>

      <div className="grid two-col">
        <div className="card">
          <h2>Today’s top 3 moments</h2>
          <p>Short, specific wins make the best future reminders.</p>
          <form onSubmit={handleCreate} style={{ display: "grid", gap: 12 }}>
            {moments.map((moment, idx) => (
              <input
                key={`moment-${idx}`}
                className="input"
                value={moment}
                onChange={(event) => updateMoment(idx, event.target.value)}
                placeholder={`Moment ${idx + 1}`}
                required
              />
            ))}
            <textarea
              className="input"
              rows={3}
              value={note}
              onChange={(event) => setNote(event.target.value)}
              placeholder="Optional note"
            />
            {error && <div className="toast">{error}</div>}
            <button className="button" type="submit" disabled={loading}>
              {loading ? "Saving..." : "Save entry"}
            </button>
          </form>
        </div>

        <div className="card">
          <h2>Generate your wrapped</h2>
          <p>Select a month to create a story based on those entries.</p>
          <div style={{ display: "grid", gap: 12 }}>
            <input
              className="input"
              type="month"
              value={month}
              onChange={(event) => setMonth(event.target.value)}
            />
            {storyError && <div className="toast">{storyError}</div>}
            <button className="button" type="button" onClick={handleCreateStory}>
              Create story
            </button>
          </div>
        </div>
      </div>

      <section style={{ marginTop: 32 }}>
        <h2>Recent entries</h2>
        <p>All your saved moments, newest first.</p>
        <div className="entry-list">
          {entries.length === 0 && (
            <div className="card">No entries yet. Add your first three moments.</div>
          )}
          {entries.map((entry) => (
            <div className="entry-card" key={entry.id}>
              <h3>{formatDate(entry.created_at)}</h3>
              <ul className="moments">
                {entry.moments?.map((moment, idx) => (
                  <li className="moment" key={`${entry.id}-moment-${idx}`}>
                    {moment}
                  </li>
                ))}
              </ul>
              {entry.note && <p className="muted">{entry.note}</p>}
            </div>
          ))}
        </div>
      </section>
    </main>
  );
}
