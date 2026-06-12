"use client";

export default function Error({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  return (
    <div
      style={{
        display: "flex",
        flexDirection: "column",
        justifyContent: "center",
        alignItems: "center",
        minHeight: "100vh",
        gap: "1rem",
        color: "var(--text-muted)",
      }}
    >
      <h2 style={{ color: "var(--red-card)" }}>試合データの読み込みに失敗しました</h2>
      <p>{error.message}</p>
      <div style={{ display: "flex", gap: "1rem" }}>
        <button
          onClick={reset}
          style={{
            padding: "0.5rem 1.5rem",
            background: "var(--bg-card)",
            border: "1px solid var(--border)",
            borderRadius: "8px",
            color: "var(--text)",
            cursor: "pointer",
          }}
        >
          再試行
        </button>
        <a
          href="/"
          style={{
            padding: "0.5rem 1.5rem",
            background: "var(--bg-card)",
            border: "1px solid var(--border)",
            borderRadius: "8px",
            color: "var(--accent)",
            textDecoration: "none",
            display: "inline-flex",
            alignItems: "center",
          }}
        >
          試合一覧に戻る
        </a>
      </div>
    </div>
  );
}
