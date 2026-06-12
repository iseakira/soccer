"use client";

import { useState } from "react";
import type { MatchStory } from "@/lib/types";
import IntroSlides from "./IntroSlides";
import ScenePlayer from "./ScenePlayer";
import PlayerSpotlight from "./PlayerSpotlight";
import styles from "./MatchViewer.module.css";

type Phase = "intro" | "scenes" | "spotlight";

export default function MatchViewer({ story }: { story: MatchStory }) {
  const [phase, setPhase] = useState<Phase>("intro");

  return (
    <div className={styles.container}>
      <header className={styles.header}>
        <a href="/" className={styles.backLink}>
          &larr; 試合一覧
        </a>
        <div className={styles.matchTitle}>
          <span className={styles.stage}>{story.stage}</span>
          <div className={styles.scoreLine}>
            <span style={{ color: story.home.color }}>{story.home.code}</span>
            <span className={styles.finalScore}>
              {story.home.score} - {story.away.score}
            </span>
            <span style={{ color: story.away.color }}>{story.away.code}</span>
          </div>
        </div>
      </header>

      <nav className={styles.phaseNav}>
        <button
          className={`${styles.phaseBtn} ${phase === "intro" ? styles.active : ""}`}
          onClick={() => setPhase("intro")}
        >
          導入
        </button>
        <button
          className={`${styles.phaseBtn} ${phase === "scenes" ? styles.active : ""}`}
          onClick={() => setPhase("scenes")}
        >
          試合の流れ
        </button>
        <button
          className={`${styles.phaseBtn} ${phase === "spotlight" ? styles.active : ""}`}
          onClick={() => setPhase("spotlight")}
        >
          注目選手
        </button>
      </nav>

      <main className={styles.main}>
        {phase === "intro" && (
          <IntroSlides
            intro={story.intro}
            story={story}
            onComplete={() => setPhase("scenes")}
          />
        )}
        {phase === "scenes" && (
          <ScenePlayer
            scenes={story.scenes}
            story={story}
            onComplete={() => setPhase("spotlight")}
          />
        )}
        {phase === "spotlight" && (
          <PlayerSpotlight story={story} />
        )}
      </main>

      <footer className="attribution">{story.attribution}</footer>
    </div>
  );
}
