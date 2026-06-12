"use client";

import { useState } from "react";
import type { Intro, MatchStory } from "@/lib/types";
import FormationSVG from "./FormationSVG";
import styles from "./IntroSlides.module.css";

interface Props {
  intro: Intro[];
  story: MatchStory;
  onComplete: () => void;
}

export default function IntroSlides({ intro, story, onComplete }: Props) {
  const [index, setIndex] = useState(0);
  const slide = intro[index];

  const goNext = () => {
    if (index < intro.length - 1) {
      setIndex(index + 1);
    } else {
      onComplete();
    }
  };

  const goPrev = () => {
    if (index > 0) setIndex(index - 1);
  };

  return (
    <div className={styles.wrapper}>
      <div className={styles.counter}>
        {index + 1} / {intro.length}
      </div>

      <div className={styles.slide}>
        {slide.kind === "context" && (
          <div className={styles.contextSlide}>
            <h2 className={styles.slideTitle}>{slide.title}</h2>
            <p className={styles.slideBody}>{slide.body}</p>
          </div>
        )}

        {slide.kind === "formation" && (
          <div className={styles.formationSlide}>
            <h2 className={styles.slideTitle}>{slide.title}</h2>
            <div className={styles.formationRow}>
              <div className={styles.formationHalf}>
                <h3 style={{ color: story.home.color }}>
                  {story.home.code} {slide.home?.formation}
                </h3>
                {slide.home && (
                  <FormationSVG
                    formation={slide.home}
                    color={story.home.color}
                    direction="right"
                  />
                )}
                <p className={styles.plan}>{slide.homePlan}</p>
              </div>
              <div className={styles.formationHalf}>
                <h3 style={{ color: story.away.color }}>
                  {story.away.code} {slide.away?.formation}
                </h3>
                {slide.away && (
                  <FormationSVG
                    formation={slide.away}
                    color={story.away.color}
                    direction="left"
                  />
                )}
                <p className={styles.plan}>{slide.awayPlan}</p>
              </div>
            </div>
          </div>
        )}

        {slide.kind === "keymen" && (
          <div className={styles.keymenSlide}>
            <h2 className={styles.slideTitle}>{slide.title}</h2>
            <div className={styles.keymenGrid}>
              {(slide.playerIds ?? []).map((pid) => {
                const player = story.players.find((p) => p.id === pid);
                if (!player) return null;
                const team = player.team === "home" ? story.home : story.away;
                return (
                  <div key={pid} className={styles.keymanCard}>
                    <div
                      className={styles.jersey}
                      style={{ background: team.color }}
                    >
                      <span className={styles.jerseyNumber}>
                        {player.number}
                      </span>
                    </div>
                    <div className={styles.keymanInfo}>
                      <strong>{player.name}</strong>
                      <span className={styles.keymanPos}>
                        {team.code} / {player.pos}
                      </span>
                      <span className={styles.keymanStats}>
                        {player.matchStats.goals}G {player.matchStats.assists}A
                        {" "}xG {player.matchStats.xg.toFixed(2)}
                      </span>
                    </div>
                  </div>
                );
              })}
            </div>
          </div>
        )}
      </div>

      <div className={styles.nav}>
        <button
          className={styles.navBtn}
          onClick={goPrev}
          disabled={index === 0}
        >
          &larr; 前へ
        </button>
        <button className={styles.navBtn} onClick={goNext}>
          {index < intro.length - 1 ? "次へ →" : "試合の流れへ →"}
        </button>
      </div>
    </div>
  );
}
