// Thin fetch wrapper shared by the frontend modules: JSON in, JSON out, and the server's {"error": ...} message
// surfaced as the thrown Error's text.
export async function getJSON(path) {
  const res = await fetch(path);
  const body = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(body.error || `${path}: HTTP ${res.status}`);
  return body;
}

export function latLonParam(latlng) {
  return `${latlng.lat.toFixed(6)},${latlng.lng.toFixed(6)}`;
}

export async function sendJSON(method, path, body) {
  const res = await fetch(path, {
    method,
    headers: body === undefined ? {} : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const reply = res.status === 204 ? {} : await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(reply.error || `${path}: HTTP ${res.status}`);
  return reply;
}
