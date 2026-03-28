const base = (import.meta.env.VITE_API_URL || "").replace(/\/$/, "");

function url(path: string): string {
  if (base) return `${base}${path}`;
  return path;
}

export type Entry = {
  id: number;
  name: string;
  calories: number;
  eatenOn: string;
};

export type Summary = {
  date: string;
  total: number;
  entries: number;
};

export async function fetchEntries(date: string): Promise<Entry[]> {
  const r = await fetch(url(`/api/entries?date=${encodeURIComponent(date)}`));
  if (!r.ok) throw new Error(await r.text());
  return r.json();
}

export async function fetchSummary(date: string): Promise<Summary> {
  const r = await fetch(url(`/api/summary?date=${encodeURIComponent(date)}`));
  if (!r.ok) throw new Error(await r.text());
  return r.json();
}

export async function createEntry(body: {
  name: string;
  calories: number;
  eatenOn: string;
}): Promise<Entry> {
  const r = await fetch(url("/api/entries"), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  if (!r.ok) throw new Error(await r.text());
  return r.json();
}

export async function deleteEntry(id: number): Promise<void> {
  const r = await fetch(url(`/api/entries/${id}`), { method: "DELETE" });
  if (r.status === 404) throw new Error("not found");
  if (!r.ok) throw new Error(await r.text());
}
