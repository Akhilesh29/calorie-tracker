import { useCallback, useEffect, useState } from "react";
import * as api from "./api";

function todayISO(): string {
  const d = new Date();
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, "0");
  const day = String(d.getDate()).padStart(2, "0");
  return `${y}-${m}-${day}`;
}

export default function App() {
  const [date, setDate] = useState(todayISO);
  const [entries, setEntries] = useState<api.Entry[]>([]);
  const [summary, setSummary] = useState<api.Summary | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [foodName, setFoodName] = useState("");
  const [calories, setCalories] = useState("");
  const [saving, setSaving] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [e, s] = await Promise.all([
        api.fetchEntries(date),
        api.fetchSummary(date),
      ]);
      setEntries(e);
      setSummary(s);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load data");
      setEntries([]);
      setSummary(null);
    } finally {
      setLoading(false);
    }
  }, [date]);

  useEffect(() => {
    void load();
  }, [load]);

  async function handleAdd(e: React.FormEvent) {
    e.preventDefault();
    const c = parseInt(calories, 10);
    if (!foodName.trim() || Number.isNaN(c) || c < 0) return;
    setSaving(true);
    setError(null);
    try {
      await api.createEntry({
        name: foodName.trim(),
        calories: c,
        eatenOn: date,
      });
      setFoodName("");
      setCalories("");
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not add entry");
    } finally {
      setSaving(false);
    }
  }

  async function handleDelete(id: number) {
    setError(null);
    try {
      await api.deleteEntry(id);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not delete");
    }
  }

  return (
    <div className="app">
      <header>
        <h1>Calorie Tracker</h1>
        <p>Log meals and see your daily total.</p>
      </header>

      {error && (
        <div className="error-banner" role="alert">
          {error}
        </div>
      )}

      <section className="card">
        <h2>Day</h2>
        <div className="date-row">
          <label htmlFor="day">Date</label>
          <input
            id="day"
            type="date"
            value={date}
            onChange={(e) => setDate(e.target.value)}
          />
        </div>
        {summary && (
          <div className="summary-stats">
            <div className="stat">
              <div className="value">{summary.total}</div>
              <div className="label">calories</div>
            </div>
            <div className="stat">
              <div className="value">{summary.entries}</div>
              <div className="label">items logged</div>
            </div>
          </div>
        )}
      </section>

      <section className="card">
        <h2>Add food</h2>
        <form className="add-form" onSubmit={handleAdd}>
          <div className="field field-wide">
            <label htmlFor="food">Food</label>
            <input
              id="food"
              type="text"
              placeholder="e.g. Oatmeal with berries"
              value={foodName}
              onChange={(e) => setFoodName(e.target.value)}
              autoComplete="off"
            />
          </div>
          <div className="field">
            <label htmlFor="cals">Calories</label>
            <input
              id="cals"
              type="number"
              min={0}
              placeholder="320"
              value={calories}
              onChange={(e) => setCalories(e.target.value)}
            />
          </div>
          <button className="primary" type="submit" disabled={saving}>
            {saving ? "Adding…" : "Add"}
          </button>
        </form>
      </section>

      <section className="card">
        <h2>Log</h2>
        {loading ? (
          <p className="loading">Loading…</p>
        ) : entries.length === 0 ? (
          <p className="empty">No entries for this day yet.</p>
        ) : (
          <ul className="entries-list">
            {entries.map((entry) => (
              <li key={entry.id}>
                <span className="entry-name">{entry.name}</span>
                <span className="entry-cals">{entry.calories} kcal</span>
                <button
                  type="button"
                  className="ghost"
                  aria-label={`Remove ${entry.name}`}
                  onClick={() => void handleDelete(entry.id)}
                >
                  Remove
                </button>
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  );
}
