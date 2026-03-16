const API_BASE = import.meta.env.VITE_API_BASE || "http://localhost:8080";
const TOKEN_KEY = "cbf_journal_token";

export function setToken(token) {
  localStorage.setItem(TOKEN_KEY, token);
}

export function getToken() {
  return localStorage.getItem(TOKEN_KEY);
}

export function clearToken() {
  localStorage.removeItem(TOKEN_KEY);
}

async function request(path, options = {}) {
  const token = getToken();
  const headers = {
    "Content-Type": "application/json",
    ...(options.headers || {})
  };
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  const response = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers
  });

  if (!response.ok) {
    const message = await response.text();
    throw new Error(message || "Request failed");
  }

  if (response.status === 204) {
    return null;
  }

  const text = await response.text();
  if (!text) {
    return null;
  }
  return JSON.parse(text);
}

export async function login(username, password) {
  const data = await request("/auth/login", {
    method: "POST",
    body: JSON.stringify({ username, password })
  });
  setToken(data.token);
  return data;
}

export async function register(username, password) {
  const data = await request("/auth/register", {
    method: "POST",
    body: JSON.stringify({ username, password })
  });
  setToken(data.token);
  return data;
}

export async function fetchMe() {
  return request("/auth/me");
}

export async function createEntry(moments, note) {
  return request("/entry/create", {
    method: "POST",
    body: JSON.stringify({ moments, note })
  });
}

export async function listEntries(month) {
  const query = month ? `?month=${month}` : "";
  return request(`/entry/list${query}`);
}

export async function getEntry(id) {
  return request(`/entry/${id}`);
}

export async function createStory(month) {
  return request("/story/create", {
    method: "POST",
    body: JSON.stringify({ month })
  });
}

export async function getStory(id) {
  return request(`/story/${id}`);
}
