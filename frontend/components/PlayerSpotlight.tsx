"use client";

import { useState } from "react";
import type { MatchStory, Player } from "@/lib/types";
import styles from "./PlayerSpotlight.module.css";

interface Props {
  story: MatchStory;
}

export default function PlayerSpotlight({ story }: Props) {
  // Show players with goals or assists, sorted by impact
  const notable = story.players.filter(
    (p) => p.matchStats.goals > 0 || p.matchStats.assists > 0
  );
  const [selectedIdx, setSelectedIdx] = useState(0);

  if (notable.length === 0) {
    return (
      <p style={{ color: "var(--text-muted)", textAlign: "center" }}>
        注目選手データがありません
      </p>
    );
  }

  const player = notable[selectedIdx];
  const team = player.team === "home" ? story.home : story.away;

  return (
    <div className={styles.wrapper}>
      <h2 className={styles.heading}>注目選手</h2>

      <div className={styles.tabs}>
        {notable.map((p, i) => {
          const t = p.team === "home" ? story.home : story.away;
          return (
            <button
              key={p.id}
              className={`${styles.tab} ${i === selectedIdx ? styles.tabActive : ""}`}
              onClick={() => setSelectedIdx(i)}
              style={i === selectedIdx ? { borderColor: t.color } : undefined}
            >
              <span className={styles.tabNumber} style={{ color: t.color }}>
                {p.number}
              </span>
              <span className={styles.tabName}>
                {p.name.split(" ").pop()}
              </span>
            </button>
          );
        })}
      </div>

      <PlayerCard player={player} team={team} />
    </div>
  );
}

function PlayerCard({
  player,
  team,
}: {
  player: Player;
  team: { name: string; code: string; color: string };
}) {
  return (
    <div className={styles.card}>
      <div className={styles.cardHeader}>
        <div className={styles.jersey} style={{ background: team.color }}>
          <span className={styles.jerseyNum}>{player.number}</span>
        </div>
        <div className={styles.headerInfo}>
          <h3 className={styles.playerName}>{player.name}</h3>
          <span className={styles.meta}>
            {team.code} / {player.pos}
          </span>
        </div>
      </div>

      <div className={styles.statsRow}>
        <StatBox label="Goals" value={player.matchStats.goals} />
        <StatBox label="Assists" value={player.matchStats.assists} />
        <StatBox label="Shots" value={player.matchStats.shots} />
        <StatBox label="xG" value={player.matchStats.xg.toFixed(2)} />
      </div>

      {player.facts.length > 0 && (
        <div className={styles.factsSection}>
          <h4 className={styles.sectionTitle}>ファクト</h4>
          {player.facts.map((f, i) => (
            <div key={i} className={styles.fact}>
              <p>{f.text}</p>
              <a
                href={f.source}
                target="_blank"
                rel="noopener noreferrer"
                className={styles.source}
              >
                出典
              </a>
            </div>
          ))}
        </div>
      )}

      {player.spotlight.length > 0 && (
        <div className={styles.spotlightSection}>
          <h4 className={styles.sectionTitle}>スポットライト</h4>
          {player.spotlight.map((s, i) => (
            <div key={i} className={styles.spotlightItem}>
              <h5>{s.title}</h5>
              <p>{s.narration}</p>
            </div>
          ))}
        </div>
      )}

      {player.facts.length === 0 && player.spotlight.length === 0 && (
        <p className={styles.noData}>
          この選手の詳細データは準備中です
        </p>
      )}
    </div>
  );
}

function StatBox({
  label,
  value,
}: {
  label: string;
  value: number | string;
}) {
  return (
    <div className={styles.statBox}>
      <span className={styles.statValue}>{value}</span>
      <span className={styles.statLabel}>{label}</span>
    </div>
  );
}
