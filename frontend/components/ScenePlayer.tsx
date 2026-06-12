"use client";

import { useState, useCallback, useEffect } from "react";
import type { Scene, MatchStory } from "@/lib/types";
import styles from "./ScenePlayer.module.css";

interface Props {
  scenes: Scene[];
  story: MatchStory;
  onComplete: () => void;
}

function sceneIcon(type: string): string {
  switch (type) {
    case "goal":
    case "penalty":
      return "\u26BD";
    case "yellow":
      return "\uD83D\uDFE8";
    case "red":
      return "\uD83D\uDFE5";
    case "bigchance":
      return "\uD83D\uDCA8";
    case "save":
      return "\uD83E\uDDE4";
    default:
      return "\u25CF";
  }
}

export default function ScenePlayer({ scenes, story, onComplete }: Props) {
  const [index, setIndex] = useState(0);
  const scene = scenes[index];

  const goNext = useCallback(() => {
    if (index < scenes.length - 1) {
      setIndex(index + 1);
    } else {
      onComplete();
    }
  }, [index, scenes.length, onComplete]);

  const goPrev = useCallback(() => {
    if (index > 0) setIndex(index - 1);
  }, [index]);

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if (e.key === "ArrowRight" || e.key === " ") {
        e.preventDefault();
        goNext();
      }
      if (e.key === "ArrowLeft") {
        e.preventDefault();
        goPrev();
      }
    };
    window.addEventListener("keydown", handler);
    return () => window.removeEventListener("keydown", handler);
  }, [goNext, goPrev]);

  if (scenes.length === 0) {
    return <p style={{ color: "var(--text-muted)", textAlign: "center" }}>場面データがありません</p>;
  }

  const teamInfo = scene.team === "home" ? story.home : story.away;

  return (
    <div className={styles.wrapper}>
      <div className={styles.progress}>
        {scenes.map((s, i) => (
          <button
            key={i}
            className={`${styles.dot} ${i === index ? styles.dotActive : ""} ${i < index ? styles.dotDone : ""}`}
            onClick={() => setIndex(i)}
            aria-label={`Scene ${i + 1}: ${s.title}`}
          >
            <span className={styles.dotIcon}>{sceneIcon(s.type)}</span>
          </button>
        ))}
      </div>

      <div className={styles.card}>
        <div className={styles.minute}>
          <span className={styles.minuteNum}>{scene.minute}&apos;</span>
          <span className={styles.icon}>{sceneIcon(scene.type)}</span>
        </div>

        <div
          className={styles.teamBadge}
          style={{ borderColor: teamInfo.color }}
        >
          {teamInfo.code}
        </div>

        <h2 className={styles.title}>{scene.title}</h2>
        <p className={styles.narration}>{scene.narration}</p>

        {scene.viz?.location && (
          <div className={styles.vizWrapper}>
            <svg
              viewBox="0 0 120 80"
              className={styles.pitchMini}
              role="img"
              aria-label="Shot location"
            >
              <rect width="120" height="80" fill="#1b5e20" rx="2" />
              <rect x="102" y="18" width="18" height="44" fill="none" stroke="#2e7d32" />
              <rect x="108" y="30" width="12" height="20" fill="none" stroke="#2e7d32" />
              <line x1="60" y1="0" x2="60" y2="80" stroke="#2e7d32" />
              <circle cx="60" cy="40" r="10" fill="none" stroke="#2e7d32" />
              <circle
                cx={scene.viz.location[0]}
                cy={scene.viz.location[1]}
                r="3"
                fill={teamInfo.color}
                stroke="#fff"
                strokeWidth="0.5"
              />
              {/* Goal line */}
              <line x1="120" y1="36" x2="120" y2="44" stroke="#fff" strokeWidth="1.5" />
            </svg>
          </div>
        )}
      </div>

      <div className={styles.nav}>
        <button
          className={styles.navBtn}
          onClick={goPrev}
          disabled={index === 0}
        >
          &larr; 前の場面
        </button>
        <span className={styles.counter}>
          {index + 1} / {scenes.length}
        </span>
        <button className={styles.navBtn} onClick={goNext}>
          {index < scenes.length - 1 ? "次の場面 →" : "注目選手へ →"}
        </button>
      </div>
    </div>
  );
}
