import Link from "next/link";
import { fetchMatches } from "@/lib/api";
import styles from "./page.module.css";

export default async function Home() {
  let matches;
  try {
    matches = await fetchMatches();
  } catch {
    return (
      <main className={styles.container}>
        <h1 className={styles.title}>Pitch</h1>
        <p className={styles.subtitle}>サーバーに接続できません。Go API サーバーを起動してください。</p>
      </main>
    );
  }

  return (
    <main className={styles.container}>
      <h1 className={styles.title}>Pitch</h1>
      <p className={styles.subtitle}>ワールドカップの名勝負を紙芝居で読もう</p>

      <div className={styles.grid}>
        {matches.map((m) => (
          <Link
            key={m.matchId}
            href={`/match/${m.matchId}`}
            className={styles.card}
          >
            <span className={styles.stage}>{m.stage}</span>
            <div className={styles.matchup}>
              <span className={styles.team}>{m.home.code}</span>
              <span className={styles.score}>
                {m.home.score} - {m.away.score}
              </span>
              <span className={styles.team}>{m.away.code}</span>
            </div>
            <span className={styles.names}>
              {m.home.name} vs {m.away.name}
            </span>
            <span className={styles.date}>{m.date}</span>
          </Link>
        ))}
      </div>

      <footer className="attribution">Data: StatsBomb</footer>
    </main>
  );
}
