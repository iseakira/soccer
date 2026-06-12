import type { MatchSummary, MatchStory } from "./types";

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

export async function fetchMatches(): Promise<MatchSummary[]> {
  const res = await fetch(`${API_BASE}/api/matches`, { cache: "no-store" });
  if (!res.ok) throw new Error("Failed to fetch matches");
  return res.json();
}

export async function fetchMatch(id: number): Promise<MatchStory> {
  const res = await fetch(`${API_BASE}/api/matches/${id}`, { cache: "no-store" });
  if (!res.ok) throw new Error(`Failed to fetch match ${id}`);
  return res.json();
}
