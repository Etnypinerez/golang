/* Cliente HTTP compartido: centraliza URL base, token JWT y manejo de errores. */
const API_BASE = window.location.origin.startsWith("http")
  && !["5500", "5173"].includes(window.location.port)
  ? "/api"
  : "http://127.0.0.1:8000/api"; // si el frontend se abre con Live Server u otro origen

const TOKEN_KEY = "cat_token";
const USER_KEY = "cat_user";

class ApiError extends Error {
  constructor(status, message, errors = []) {
    super(message);
    this.status = status;
    this.errors = errors; // [{field, message}]
  }
}

const Auth = {
  get token() { return localStorage.getItem(TOKEN_KEY); },
  get user() {
    try { return JSON.parse(localStorage.getItem(USER_KEY)); } catch { return null; }
  },
  save({ access_token, user }) {
    localStorage.setItem(TOKEN_KEY, access_token);
    localStorage.setItem(USER_KEY, JSON.stringify(user));
  },
  clear() {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(USER_KEY);
  },
};

async function apiRequest(path, { method = "GET", body, params, auth = true, signal } = {}) {
  const url = new URL(API_BASE + path, window.location.origin);
  if (params) {
    Object.entries(params).forEach(([k, v]) => {
      if (v !== undefined && v !== null && v !== "") url.searchParams.set(k, v);
    });
  }
  const headers = { Accept: "application/json" };
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (auth && Auth.token) headers.Authorization = `Bearer ${Auth.token}`;

  let response;
  try {
    response = await fetch(url, {
      method, headers, signal,
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });
  } catch (err) {
    if (err.name === "AbortError") throw err;
    throw new ApiError(0, "No se pudo conectar con el servidor. ¿Está corriendo el backend?");
  }

  const data = await response.json().catch(() => null);

  if (!response.ok) {
    // Token expirado/inválido en una ruta protegida -> volver al login
    if (response.status === 401 && auth) {
      Auth.clear();
      if (!location.pathname.endsWith("index.html") && location.pathname !== "/") {
        location.href = "index.html?expired=1";
      }
    }
    const message = typeof data?.detail === "string" ? data.detail : `Error ${response.status}`;
    throw new ApiError(response.status, message, data?.errors || []);
  }
  return data;
}

function escapeHtml(str) {
  return String(str ?? "").replace(/[&<>"']/g, (c) => (
    { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]
  ));
}

function debounce(fn, ms = 300) {
  let t;
  return (...args) => { clearTimeout(t); t = setTimeout(() => fn(...args), ms); };
}
