export default function Loading() {
  return (
    <div
      style={{
        display: "flex",
        justifyContent: "center",
        alignItems: "center",
        minHeight: "100vh",
        color: "var(--text-muted)",
        fontSize: "1.1rem",
      }}
    >
      読み込み中...
    </div>
  );
}
