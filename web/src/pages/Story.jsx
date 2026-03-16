import React, { useEffect, useMemo, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { getStory } from "../api.js";

function formatMonth(value) {
  const [year, month] = value.split("-").map(Number);
  const date = new Date(year, month - 1, 1);
  return date.toLocaleDateString(undefined, { year: "numeric", month: "long" });
}

function formatDate(value) {
  const date = new Date(value);
  return date.toLocaleDateString(undefined, {
    year: "numeric",
    month: "short",
    day: "numeric"
  });
}

export default function Story() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [story, setStory] = useState(null);
  const [error, setError] = useState("");
  const [index, setIndex] = useState(0);

  useEffect(() => {
    async function load() {
      try {
        const data = await getStory(id);
        setStory(data);
        setIndex(0);
      } catch (err) {
        setError(err.message || "Failed to load story");
      }
    }
    load();
  }, [id]);

  const slides = useMemo(() => {
    if (!story) return [];
    const items = [];
    story.highlights?.forEach((highlight, idx) => {
      items.push({
        type: "highlight",
        title: `Highlight ${idx + 1}`,
        content: highlight
      });
    });
    story.entries?.forEach((entry) => {
      items.push({
        type: "entry",
        title: formatDate(entry.created_at),
        content: entry.moments || [],
        note: entry.note
      });
    });
    return items;
  }, [story]);

  if (error) {
    return (
      <main>
        <div className="card">
          <h2>Story unavailable</h2>
          <p>{error}</p>
          <button className="button" type="button" onClick={() => navigate("/app")}>
            Back to app
          </button>
        </div>
      </main>
    );
  }

  if (!story) {
    return (
      <main>
        <div className="card">Loading story...</div>
      </main>
    );
  }

  const active = slides[index];

  return (
    <main>
      <div className="header">
        <div>
          <span className="badge">Wrapped for {formatMonth(story.month)}</span>
          <h1>Your monthly story</h1>
          <p>Relive your brightest moments, one card at a time.</p>
        </div>
        <button className="button ghost" type="button" onClick={() => navigate("/app")}>
          Back to app
        </button>
      </div>

      <div className="story-shell">
        <div className="story-slide">
          <h2>{active?.title}</h2>
          {active?.type === "highlight" && <p>{active.content}</p>}
          {active?.type === "entry" && (
            <>
              <ul className="moments">
                {active.content.map((moment, idx) => (
                  <li className="moment" key={`slide-${idx}`}>
                    {moment}
                  </li>
                ))}
              </ul>
              {active.note && <p className="muted">{active.note}</p>}
            </>
          )}
        </div>
        <div className="story-nav">
          <button
            className="button secondary"
            type="button"
            disabled={index === 0}
            onClick={() => setIndex((prev) => Math.max(prev - 1, 0))}
          >
            Previous
          </button>
          <div className="muted">
            {index + 1} / {slides.length}
          </div>
          <button
            className="button"
            type="button"
            disabled={index >= slides.length - 1}
            onClick={() => setIndex((prev) => Math.min(prev + 1, slides.length - 1))}
          >
            Next
          </button>
        </div>
      </div>
    </main>
  );
}
